// Command evalmeeting measures meeting transcription with speaker labels on
// AMI meetings: DER of the diarizer and word speaker accuracy of the
// labelled transcript (see experiments/README.md). A threshold of 0 runs
// the production diarizer.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/meeting"
	"gitlab.com/integral-inference/dictatr/internal/speech"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

type segment struct {
	Start   float64 `json:"start"`
	End     float64 `json:"end"`
	Speaker string  `json:"speaker"`
}

type meetingItem struct {
	Wav      string    `json:"wav"`
	Segments []segment `json:"segments"`
	Seconds  float64   `json:"seconds"`
}

var models = os.ExpandEnv("$HOME/.local/share/dictatr/models")

// tokensFor runs the production transcript stream over the meeting the way
// the daemon does and caches the tokens next to the WAV, as
// NAME[.tag].tokens.json, with their text in NAME[.tag].tokens.txt.
func tokensFor(m meetingItem, speed float64, tag string, normalize bool) []transcript.Token {
	base := strings.TrimSuffix(m.Wav, ".wav")
	if tag != "" {
		base += "." + tag
	}
	cache := base + ".tokens.json"
	if data, err := os.ReadFile(cache); err == nil {
		var toks []transcript.Token
		if json.Unmarshal(data, &toks) == nil {
			return toks
		}
	}
	all, _, err := audio.ReadWAV(m.Wav)
	if err != nil {
		panic(err)
	}
	rec, err := speech.NewOffline(filepath.Join(models, "sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"), 4)
	if err != nil {
		panic(err)
	}
	defer rec.Close()
	var inflight atomic.Int32
	dec := func(s []float32) ([]transcript.Token, error) {
		inflight.Add(1)
		defer inflight.Add(-1)
		if normalize {
			s = audio.Normalized(s)
		}
		toks, err := rec.Recognize(s)
		out := make([]transcript.Token, len(toks))
		for i, t := range toks {
			out[i] = transcript.Token{Text: t.Text, Start: t.Start}
		}
		return out, err
	}
	cfg := so.VadModelConfig{SileroVad: so.SileroVadModelConfig{Model: filepath.Join(models, "silero_vad_v5.onnx"),
		Threshold: 0.5, MinSilenceDuration: 0.5, MinSpeechDuration: 0.25, WindowSize: 512, MaxSpeechDuration: 20},
		SampleRate: 16000, NumThreads: 1, Provider: "cpu"}
	vad := so.NewVoiceActivityDetector(&cfg, 30)
	defer so.DeleteVoiceActivityDetector(vad)
	s := transcript.New(dec, transcript.Options{})
	quiet, long := 0, false
	var step time.Duration
	if speed > 0 {
		step = time.Duration(float64(100*time.Millisecond) / speed)
	}
	// settle waits for decodes as if the recognizer were infinitely fast.
	settle := func() {
		if speed > 0 {
			return
		}
		time.Sleep(2 * time.Millisecond) // under load the decode may not have started yet
		for inflight.Load() > 0 {
			time.Sleep(200 * time.Microsecond)
		}
	}
	next := time.Now()
	for pos := 0; pos+1600 <= len(all); pos += 1600 {
		time.Sleep(time.Until(next))
		next = next.Add(step)
		blk := all[pos : pos+1600]
		for i := 0; i < len(blk); i += 512 {
			vad.AcceptWaveform(blk[i:min(i+512, len(blk))])
		}
		sp := vad.IsSpeech()
		s.Append(blk, sp)
		settle()
		if sp {
			quiet, long = 0, false
		} else if quiet++; !long && quiet >= 15 {
			s.Pause(true)
			long = true
		}
		popped := false
		for !vad.IsEmpty() {
			popped = popped || len(vad.Front().Samples) >= 8000
			vad.Pop()
		}
		if popped {
			s.Pause(false)
		}
		settle()
	}
	toks, err := s.Finish()
	if err != nil {
		panic(err)
	}
	data, _ := json.Marshal(toks)
	_ = os.WriteFile(cache, data, 0o644)
	_ = os.WriteFile(base+".tokens.txt", []byte(transcript.Text(toks)), 0o644)
	return toks
}

func diarize(samples []float32, embedding string, threshold float64, seg float64) ([]speech.Region, time.Duration) {
	if threshold == 0 { // the production diarizer and its threshold
		d, err := speech.NewDiarizer(filepath.Join(models, "sherpa-onnx-pyannote-segmentation-3-0/model.int8.onnx"), embedding, 4)
		if err != nil {
			panic(err)
		}
		defer d.Close()
		t0 := time.Now()
		out, err := d.Process(samples, nil)
		if err != nil {
			panic(err)
		}
		return out, time.Since(t0)
	}
	cfg := so.OfflineSpeakerDiarizationConfig{
		Segmentation: so.OfflineSpeakerSegmentationModelConfig{
			Pyannote:   so.OfflineSpeakerSegmentationPyannoteModelConfig{Model: filepath.Join(models, "sherpa-onnx-pyannote-segmentation-3-0/model.int8.onnx"), WindowShiftRatio: float32(seg)},
			NumThreads: 4, Provider: "cpu"},
		Embedding:      so.SpeakerEmbeddingExtractorConfig{Model: embedding, NumThreads: 4, Provider: "cpu"},
		Clustering:     so.FastClusteringConfig{NumClusters: -1, Threshold: float32(threshold)},
		MinDurationOn:  0.3,
		MinDurationOff: 0.5,
	}
	sd := so.NewOfflineSpeakerDiarization(&cfg)
	if sd == nil {
		panic("diarizer")
	}
	defer so.DeleteOfflineSpeakerDiarization(sd)
	t0 := time.Now()
	segs := sd.Process(samples)
	out := make([]speech.Region, len(segs))
	for i, s := range segs {
		out[i] = speech.Region{Start: float64(s.Start), End: float64(s.End), Speaker: s.Speaker}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out, time.Since(t0)
}

// der is frame-based (10 ms) with a 0.25 s collar around reference
// boundaries, overlap scored, after a greedy one-to-one speaker mapping.
func der(ref []segment, hyp []speech.Region, seconds float64) (float64, int) {
	n := int(seconds*100) + 1
	refAt := make([][]string, n)
	hypAt := make([][]int, n)
	collar := make([]bool, n)
	for _, s := range ref {
		for f := int(s.Start * 100); f < int(s.End*100) && f < n; f++ {
			refAt[f] = append(refAt[f], s.Speaker)
		}
		for _, b := range []float64{s.Start, s.End} {
			for f := max(0, int((b-0.25)*100)); f < min(n, int((b+0.25)*100)); f++ {
				collar[f] = true
			}
		}
	}
	hypSpk := map[int]bool{}
	for _, h := range hyp {
		hypSpk[h.Speaker] = true
		for f := max(0, int(h.Start*100)); f < int(h.End*100) && f < n; f++ {
			hypAt[f] = append(hypAt[f], h.Speaker)
		}
	}
	co := map[[2]string]int{}
	for f := range n {
		if collar[f] {
			continue
		}
		for _, r := range refAt[f] {
			for _, h := range hypAt[f] {
				co[[2]string{fmt.Sprint(h), r}]++
			}
		}
	}
	mapping := greedy(co)
	var total, errs int
	for f := range n {
		if collar[f] {
			continue
		}
		r, h := refAt[f], hypAt[f]
		total += len(r)
		correct := 0
		used := map[string]bool{}
		for _, x := range h {
			if m, ok := mapping[fmt.Sprint(x)]; ok && !used[m] {
				for _, y := range r {
					if y == m {
						correct++
						used[m] = true
						break
					}
				}
			}
		}
		errs += max(len(r), len(h)) - correct
	}
	return float64(errs) / float64(total), len(hypSpk)
}

func greedy(co map[[2]string]int) map[string]string {
	type pair struct {
		k [2]string
		v int
	}
	var ps []pair
	for k, v := range co {
		ps = append(ps, pair{k, v})
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].v > ps[j].v })
	m := map[string]string{}
	usedRef := map[string]bool{}
	for _, p := range ps {
		if _, ok := m[p.k[0]]; ok || usedRef[p.k[1]] {
			continue
		}
		m[p.k[0]] = p.k[1]
		usedRef[p.k[1]] = true
	}
	return m
}

// wordAccuracy spreads each line's words over its span and scores the words
// spoken while exactly one reference speaker talks.
func wordAccuracy(ref []segment, lines []meeting.SpeechLine) (float64, int) {
	type wordAt struct {
		t   float64
		spk int
	}
	var ws []wordAt
	for _, l := range lines {
		n := len(strings.Fields(l.Text))
		for i := range n {
			ws = append(ws, wordAt{l.Start + (l.End-l.Start)*(float64(i)+0.5)/float64(n), l.Speaker})
		}
	}
	co := map[[2]string]int{}
	var scored []struct {
		h string
		r string
	}
	for _, w := range ws {
		var active []string
		for _, s := range ref {
			if w.t >= s.Start && w.t < s.End {
				active = append(active, s.Speaker)
			}
		}
		if len(active) != 1 {
			continue
		}
		h := fmt.Sprint(w.spk)
		co[[2]string{h, active[0]}]++
		scored = append(scored, struct{ h, r string }{h, active[0]})
	}
	m := greedy(co)
	ok := 0
	for _, s := range scored {
		if m[s.h] == s.r {
			ok++
		}
	}
	return float64(ok) / math.Max(1, float64(len(scored))), len(scored)
}

// oldLines reproduces the previous meeting pipeline: each diarized region is
// transcribed on its own in 20 s chunks.
func oldLines(samples []float32, regions []speech.Region) []meeting.SpeechLine {
	rec, err := speech.NewOffline(filepath.Join(models, "sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"), 4)
	if err != nil {
		panic(err)
	}
	defer rec.Close()
	const chunk = 20 * 16000
	var lines []meeting.SpeechLine
	for _, r := range regions {
		start := max(0, min(len(samples), int(r.Start*16000)))
		stop := max(start, min(len(samples), int(r.End*16000)))
		for off := start; off < stop; off += chunk {
			end := min(stop, off+chunk)
			if end-off < 16000/3 {
				continue
			}
			toks, _ := rec.Recognize(samples[off:end])
			var b strings.Builder
			for _, t := range toks {
				b.WriteString(t.Text)
			}
			if text := strings.TrimSpace(b.String()); text != "" {
				lines = append(lines, meeting.SpeechLine{Start: float64(off) / 16000, End: float64(end) / 16000,
					Speaker: r.Speaker, Text: text})
			}
		}
	}
	return lines
}

func countWords(lines []meeting.SpeechLine) int {
	n := 0
	for _, l := range lines {
		n += len(strings.Fields(l.Text))
	}
	return n
}

func main() {
	limit := flag.Int("n", 3, "meetings")
	speed := flag.Float64("speed", 16, "transcript pacing (x real time)")
	embedding := flag.String("embedding", filepath.Join(models, "nemo_en_titanet_small.onnx"), "")
	thresholds := flag.String("thresholds", "0", "comma-separated clustering thresholds (0 = the production diarizer)")
	shift := flag.Float64("shift", 0.1, "segmentation window shift ratio")
	old := flag.Bool("old", false, "also score the previous per-region pipeline and write both transcripts next to the WAV")
	normalize := flag.Bool("normalize", false, "decode windows through audio.Normalized")
	tag := flag.String("tag", "", "cache the transcript as NAME.TAG.tokens.json (\"\" = NAME.tokens.json)")
	manifest := flag.String("manifest", "data/meeting-bench/meetings/manifest.json", "")
	flag.Parse()
	var items []meetingItem
	data, err := os.ReadFile(*manifest)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &items); err != nil {
		panic(err)
	}
	if *limit < len(items) {
		items = items[:*limit]
	}
	for _, th := range strings.Split(*thresholds, ",") {
		var t float64
		fmt.Sscanf(th, "%g", &t)
		var sumDER, sumWSA float64
		for _, m := range items {
			toks := tokensFor(m, *speed, *tag, *normalize)
			samples, _, err := audio.ReadWAV(m.Wav)
			if err != nil {
				panic(err)
			}
			regions, dt := diarize(samples, *embedding, t, *shift)
			d, nspk := der(m.Segments, regions, m.Seconds)
			lines := meeting.Lines(toks, regions)
			wsa, scored := wordAccuracy(m.Segments, lines)
			sumDER += d
			sumWSA += wsa
			labels := map[int]bool{}
			for _, l := range lines {
				labels[l.Speaker] = true
			}
			fmt.Printf("  %s th=%.2f DER=%.1f%% speakers=%d labelled=%d word-speaker-acc=%.1f%% (%d words, %d recognized) diarize=%v (%.0fx rt)\n",
				filepath.Base(m.Wav), t, 100*d, nspk, len(labels), 100*wsa, scored, countWords(lines), dt.Round(time.Millisecond), m.Seconds/dt.Seconds())
			if *old {
				t0 := time.Now()
				ol := oldLines(samples, regions)
				owsa, oscored := wordAccuracy(m.Segments, ol)
				fmt.Printf("    previous pipeline: word-speaker-acc=%.1f%% (%d words, %d recognized) asr-after-stop=%v\n",
					100*owsa, oscored, countWords(ol), time.Since(t0).Round(time.Second))
				sort.SliceStable(ol, func(i, j int) bool { return ol[i].Start < ol[j].Start })
				var b strings.Builder
				for _, l := range ol {
					b.WriteString(l.Text + "\n")
				}
				_ = os.WriteFile(strings.TrimSuffix(m.Wav, ".wav")+".old.txt", []byte(b.String()), 0o644)
				_ = os.WriteFile(strings.TrimSuffix(m.Wav, ".wav")+".new.txt", []byte(transcript.Text(toks)), 0o644)
			}
		}
		fmt.Printf("th=%.2f emb=%s mean DER=%.1f%% mean word-speaker-acc=%.1f%%\n", t, filepath.Base(*embedding),
			100*sumDER/float64(len(items)), 100*sumWSA/float64(len(items)))
	}
}
