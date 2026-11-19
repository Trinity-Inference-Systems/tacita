// Command bgvoice measures the background-voice filter (internal/voice) on
// AMI headset speech: each "dictation" is one participant's own headset
// recording, with other people's speech from other meetings mixed in,
// reverberant and quieter, in the pauses or over the speaker. The
// participant's voice is enrolled from a different meeting.
//
//	bgvoice -step build   writes the mixtures and enrollment recordings
//	bgvoice -step run     transcribes each mixture the way a dictation is
//	                      (VAD, transcript.Stream, voice.Tracker) and caches
//	                      the tokens and measurements
//	bgvoice -step score   scores the filter (no re-decoding), sweeping
//	                      thresholds with -sweep
//
// See experiments/README.md, "Background voices".
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/speech"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
	"gitlab.com/integral-inference/dictatr/internal/voice"
)

const rate = audio.SampleRate

type segment struct {
	Wav, Reference, Meeting, Speaker string
	Seconds                          float64
}

type item struct {
	ID        string `json:"id"`
	Speaker   string `json:"speaker"`
	Condition string `json:"condition"`
	Wav       string `json:"wav"`
	Reference string `json:"reference"`
	Enroll    string `json:"enroll"`
}

type cached struct {
	Tokens  []transcript.Token `json:"tokens"`
	Session voice.Session      `json:"session"`
	Seconds float64            `json:"decode_seconds"`
}

var segName = regexp.MustCompile(`AMI_([A-Z]+[0-9]+[a-d])_H0[0-9]_([A-Z0-9]+)_`)

func loadSegments(manifest string) []segment {
	data, err := os.ReadFile(manifest)
	if err != nil {
		log.Fatal(err)
	}
	var raw []struct {
		Wav, Reference string
		Seconds        float64
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		log.Fatal(err)
	}
	var out []segment
	for _, r := range raw {
		m := segName.FindStringSubmatch(filepath.Base(r.Wav))
		if m == nil {
			continue
		}
		out = append(out, segment{Wav: r.Wav, Reference: r.Reference, Meeting: m[1], Speaker: m[2], Seconds: r.Seconds})
	}
	return out
}

func words(s string) int { return len(strings.Fields(s)) }

func read(path string) []float32 {
	s, r, err := audio.ReadWAV(path)
	if err != nil || r != rate {
		log.Fatalf("%s: %v (rate %d)", path, err, r)
	}
	return s
}

// activeRMS is the RMS of frames within 30 dB of the loudest frame.
func activeRMS(x []float32) float64 {
	const f = rate / 50
	var levels []float64
	for at := 0; at+f <= len(x); at += f {
		var s float64
		for _, v := range x[at : at+f] {
			s += float64(v) * float64(v)
		}
		levels = append(levels, s/f)
	}
	if len(levels) == 0 {
		return 0
	}
	top := slices.Max(levels)
	var sum float64
	n := 0
	for _, l := range levels {
		if l > top/1000 {
			sum += l
			n++
		}
	}
	return math.Sqrt(sum / float64(n))
}

// reverb convolves with a synthetic room: the direct sound plus an
// exponentially decaying noise tail (RT60 0.4 s), heard from across a room.
func reverb(x []float32, rng *rand.Rand) []float32 {
	const taps = rate * 2 / 5
	rir := make([]float32, taps)
	rir[0] = 0.6
	decay := math.Log(1000) / taps // -60 dB over the tail
	for i := rate / 200; i < taps; i++ {
		rir[i] = float32(rng.NormFloat64() * 0.08 * math.Exp(-decay*float64(i)))
	}
	out := make([]float32, len(x)+taps)
	for i, v := range x {
		if v == 0 {
			continue
		}
		for k := 0; k < taps; k += 2 { // every other tap: half the work, same room
			out[i+k] += v * rir[k] * 2
		}
	}
	return out
}

func scale(x []float32, g float64) []float32 {
	out := make([]float32, len(x))
	for i, v := range x {
		out[i] = float32(float64(v) * g)
	}
	return out
}

func mixAt(dst []float32, src []float32, at int) []float32 {
	if need := at + len(src); need > len(dst) {
		dst = append(dst, make([]float32, need-len(dst))...)
	}
	for i, v := range src {
		dst[at+i] += v
	}
	return dst
}

func build(segs []segment, out string, speakers, dicts int) {
	rng := rand.New(rand.NewPCG(1, 1))
	bySpeaker := map[string][]segment{}
	for _, s := range segs {
		bySpeaker[s.Speaker] = append(bySpeaker[s.Speaker], s)
	}
	var names []string
	for n := range bySpeaker {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return len(bySpeaker[names[i]]) > len(bySpeaker[names[j]]) })
	names = names[:min(speakers, len(names))]
	sort.Strings(names)
	series := func(m string) string { return m[:len(m)-1] }
	var items []item
	for _, spk := range names {
		own := bySpeaker[spk]
		sort.Slice(own, func(i, j int) bool { return own[i].Wav < own[j].Wav })
		usable := func(s segment) bool { return s.Seconds >= 2 && s.Seconds <= 8 && words(s.Reference) >= 4 }
		seconds := map[string]float64{}
		for _, s := range own {
			if usable(s) {
				seconds[s.Meeting] += s.Seconds
			}
		}
		var ms []string
		for m := range seconds {
			ms = append(ms, m)
		}
		sort.Slice(ms, func(i, j int) bool {
			return seconds[ms[i]] > seconds[ms[j]] || seconds[ms[i]] == seconds[ms[j]] && ms[i] < ms[j]
		})
		if len(ms) < 2 {
			continue
		}
		// Enrollment: about 30 s from the meeting with the most of it.
		var enroll []float32
		for _, s := range own {
			if s.Meeting == ms[0] && usable(s) {
				enroll = append(enroll, read(s.Wav)...)
				enroll = append(enroll, make([]float32, rate*3/10)...)
				if len(enroll) >= 32*rate {
					break
				}
			}
		}
		enrollPath := filepath.Join(out, "enroll", spk+".wav")
		must(os.MkdirAll(filepath.Dir(enrollPath), 0o755))
		_ = os.Remove(enrollPath)
		must(audio.WriteWAV(enrollPath, enroll, rate))
		// Test material from the other meetings, background from other series.
		var test, background []segment
		for _, s := range own {
			if s.Meeting != ms[0] && s.Seconds >= 2.5 && s.Seconds <= 10 && words(s.Reference) >= 5 {
				test = append(test, s)
			}
		}
		for _, s := range segs {
			if series(s.Meeting) != series(own[0].Meeting) && s.Seconds >= 2 && s.Seconds <= 5 && words(s.Reference) >= 4 {
				background = append(background, s)
			}
		}
		for d := 0; d < dicts && len(test) >= 4; d++ {
			at := rng.IntN(len(test) - 3)
			parts := test[at : at+4]
			test = append(test[:at], test[at+4:]...)
			var target [][]float32
			var refs []string
			for _, p := range parts {
				target = append(target, read(p.Wav))
				refs = append(refs, p.Reference)
			}
			level := activeRMS(slices.Concat(target...))
			bg := func(gainDB float64) []float32 {
				b := read(background[rng.IntN(len(background))].Wav)
				b = reverb(b, rng)
				return scale(b, level*math.Pow(10, gainDB/20)/max(activeRMS(b), 1e-6))
			}
			for _, cond := range []string{"clean", "gap-12", "gap-6", "over-12"} {
				gap := int(0.8 * rate)
				var mix []float32
				pos := 0
				for i, t := range target {
					mix = mixAt(mix, t, pos)
					end := pos + len(t)
					switch {
					case strings.HasPrefix(cond, "gap") && i < len(target)-1:
						var g float64
						fmt.Sscanf(cond, "gap%f", &g)
						b := bg(g)
						mix = mixAt(mix, b, end+rate*4/10)
						end += rate*4/10 + len(b) - rate*2/10
					case cond == "over-12" && i%2 == 0:
						mix = mixAt(mix, bg(-12), pos+len(t)*2/5)
						end = max(end, len(mix)-gap)
					}
					pos = end + gap
				}
				mix = append(mix, make([]float32, rate)...)
				for i := range mix { // a quiet room, not digital silence
					mix[i] += float32(rng.NormFloat64() * 3e-4)
				}
				id := fmt.Sprintf("%s-%d-%s", spk, d, cond)
				path := filepath.Join(out, "items", id+".wav")
				must(os.MkdirAll(filepath.Dir(path), 0o755))
				_ = os.Remove(path)
				must(audio.WriteWAV(path, mix, rate))
				items = append(items, item{ID: id, Speaker: spk, Condition: cond, Wav: path,
					Reference: strings.Join(refs, " "), Enroll: enrollPath})
			}
		}
	}
	data, _ := json.MarshalIndent(items, "", " ")
	must(os.WriteFile(filepath.Join(out, "items.json"), data, 0o644))
	log.Printf("%d items from %d speakers", len(items), len(names))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func loadItems(out string) []item {
	data, err := os.ReadFile(filepath.Join(out, "items.json"))
	must(err)
	var items []item
	must(json.Unmarshal(data, &items))
	return items
}

// run transcribes each mixture as the daemon transcribes a dictation and
// caches the tokens and the tracker's measurements.
func run(out, models string, threads int) {
	items := loadItems(out)
	vad, err := speech.NewVAD(speech.VADConfig{Model: filepath.Join(models, "silero_vad_v5.onnx"), Threshold: 0.5,
		MinSilenceDuration: 0.5, MaxSpeechDuration: 20})
	must(err)
	rec, err := speech.NewOffline(filepath.Join(models, "parakeet-unified-en-0.6b-int8-pw"), threads)
	must(err)
	emb, err := speech.NewSpeakerEmbedder(filepath.Join(models, "nemo_en_titanet_small.onnx"))
	must(err)
	dec := func(s []float32) ([]transcript.Token, error) {
		toks, err := rec.Recognize(audio.Normalized(s))
		out := make([]transcript.Token, len(toks))
		for i, t := range toks {
			out[i] = transcript.Token{Text: t.Text, Start: t.Start, LogProb: t.LogProb}
		}
		return out, err
	}
	profiles := map[string]*voice.Profile{}
	cacheDir := filepath.Join(out, "cache")
	must(os.MkdirAll(cacheDir, 0o755))
	for _, it := range items {
		path := filepath.Join(cacheDir, it.ID+".json")
		if _, err := os.Stat(path); err == nil {
			continue
		}
		p := profiles[it.Speaker]
		if p == nil {
			p, err = voice.Enroll(emb, read(it.Enroll), "nemo_en_titanet_small.onnx", "")
			must(err)
			profiles[it.Speaker] = p
			log.Printf("%s enrolled: self %v", it.Speaker, p.Self)
		}
		samples := read(it.Wav)
		vad.Clear()
		tr := voice.NewTracker(emb, p)
		tr.Unpaced()
		st := transcript.New(dec, transcript.Options{})
		t0 := time.Now()
		quiet, long := 0, false
		const block = rate / 10
		for at := 0; at+block <= len(samples); at += block {
			b := samples[at : at+block]
			vad.Accept(b)
			sp := vad.IsSpeech()
			tr.Add(b, sp)
			st.Append(b, sp)
			if sp {
				quiet, long = 0, false
			} else if quiet++; !long && quiet >= 15 {
				st.Pause(true)
				long = true
			}
			for _, s := range vad.PopSegments() {
				if s >= 0.5 && !long {
					st.Pause(false)
					break
				}
			}
		}
		tr.Flush()
		toks, err := st.Finish()
		must(err)
		c := cached{Tokens: toks, Session: tr.Wait(), Seconds: time.Since(t0).Seconds()}
		data, _ := json.Marshal(c)
		must(os.WriteFile(path, data, 0o644))
		log.Printf("%s %.1fs: %s", it.ID, c.Seconds, transcript.Text(toks))
	}
}

var punct = regexp.MustCompile(`[^a-z0-9' ]+`)

func norm(s string) []string {
	s = strings.ToLower(strings.ReplaceAll(s, "-", " "))
	s = punct.ReplaceAllString(s, " ")
	var out []string
	for _, w := range strings.Fields(s) {
		if w = strings.Trim(w, "'"); w != "" {
			out = append(out, w)
		}
	}
	return out
}

func align(ref, hyp []string) (sub, del, ins int) {
	n, m := len(ref), len(hyp)
	cost := make([][]int, n+1)
	for i := range cost {
		cost[i] = make([]int, m+1)
		cost[i][0] = i
	}
	for j := 0; j <= m; j++ {
		cost[0][j] = j
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			c := cost[i-1][j-1]
			if ref[i-1] != hyp[j-1] {
				c++
			}
			cost[i][j] = min(c, cost[i-1][j]+1, cost[i][j-1]+1)
		}
	}
	for i, j := n, m; i > 0 || j > 0; {
		switch {
		case i > 0 && j > 0 && ref[i-1] == hyp[j-1] && cost[i][j] == cost[i-1][j-1]:
			i, j = i-1, j-1
		case i > 0 && j > 0 && cost[i][j] == cost[i-1][j-1]+1:
			sub++
			i, j = i-1, j-1
		case i > 0 && cost[i][j] == cost[i-1][j]+1:
			del++
			i--
		default:
			ins++
			j--
		}
	}
	return
}

type tally struct{ words, sub, del, ins, dropped int }

func (t tally) wer() float64 { return 100 * float64(t.sub+t.del+t.ins) / float64(max(t.words, 1)) }

func (t tally) String() string {
	return fmt.Sprintf("%5.1f%% (S%d D%d I%d)", t.wer(), t.sub, t.del, t.ins)
}

type scored struct {
	it item
	c  cached
}

func loadCache(out, dir string) []scored {
	var all []scored
	for _, it := range loadItems(out) {
		data, err := os.ReadFile(filepath.Join(out, dir, it.ID+".json"))
		if err != nil {
			continue
		}
		var c cached
		must(json.Unmarshal(data, &c))
		all = append(all, scored{it, c})
	}
	return all
}

var conditions = []string{"clean", "gap-12", "gap-6", "over-12"}

// evaluate scores every item with opts; noVoice drops the voice checks so
// only loudness and confidence decide.
func evaluate(all []scored, opts *voice.Options, noVoice bool) map[string]tally {
	res := map[string]tally{}
	for _, s := range all {
		toks := s.c.Tokens
		t := res[s.it.Condition]
		if opts != nil {
			sess := s.c.Session
			if noVoice {
				sess.Windows = nil
			}
			var ws []voice.Word
			toks, ws = voice.Filter(toks, sess, *opts)
			for _, w := range ws {
				if w.Drop {
					t.dropped++
				}
			}
		}
		ref := norm(s.it.Reference)
		sub, del, ins := align(ref, norm(transcript.Text(toks)))
		t.words += len(ref)
		t.sub += sub
		t.del += del
		t.ins += ins
		res[s.it.Condition] = t
	}
	return res
}

func row(name string, r map[string]tally) string {
	var b strings.Builder
	fmt.Fprintf(&b, "| %s |", name)
	for _, c := range conditions {
		fmt.Fprintf(&b, " %s |", r[c])
	}
	return b.String()
}

func score(out string, sweep bool) {
	all := loadCache(out, "cache")
	log.Printf("%d items scored", len(all))
	fmt.Printf("| Filter | %s |\n|---|---|---|---|---|\n", strings.Join(conditions, " | "))
	base := evaluate(all, nil, false)
	fmt.Println(row("off", base))
	d := voice.DefaultOptions
	if o := os.Getenv("OPTS"); o != "" { // e.g. OPTS='{"NotYou":0.25}' over the defaults
		must(json.Unmarshal([]byte(o), &d))
	}
	fmt.Println(row("loudness + confidence", evaluate(all, &d, true)))
	fmt.Println(row("+ voice", evaluate(all, &d, false)))
	if os.Getenv("EXPLAIN") != "" {
		// The speaker's own words the filter removed from clean dictations.
		for _, s := range all {
			if s.it.Condition != "clean" {
				continue
			}
			_, ws := voice.Filter(s.c.Tokens, s.c.Session, d)
			for _, w := range ws {
				if w.Drop {
					fmt.Printf("%s %-14q level %.0f lp %.2f voice %.2f (%v)\n", s.it.ID, w.Text, w.Level, w.LogProb, w.Score, w.Scored)
				}
			}
		}
	}
	if !sweep {
		return
	}
	// Grid. For each budget of extra errors on clean speech (the speaker's
	// own words lost), the configuration that removes the most background.
	type cand struct {
		o voice.Options
		r map[string]tally
		v bool
	}
	var cands []cand
	for _, quiet := range []float32{8, 10, 15} {
		for _, lp := range []float64{-0.5, -1.0, -1.5} {
			for _, notYou := range []float32{0.15, 0.2, 0.25, 0.3} {
				for _, sure := range []float32{0.05, 0.1} {
					for _, you := range []float32{0.35, 0.45} {
						o := voice.Options{QuietDB: quiet, VeryQuietDB: quiet + 10, UnsureLogProb: lp,
							NotYou: notYou, SureNotYou: sure, You: you}
						cands = append(cands, cand{o, evaluate(all, &o, false), true})
					}
				}
			}
			o := voice.Options{QuietDB: quiet, VeryQuietDB: quiet + 10, UnsureLogProb: lp, You: 2}
			cands = append(cands, cand{o, evaluate(all, &o, true), false})
		}
	}
	errs := func(r map[string]tally) (clean, noisy int) {
		for c, t := range r {
			e := t.sub + t.del + t.ins
			if c == "clean" {
				clean = e
			} else {
				noisy += e
			}
		}
		return
	}
	baseClean, _ := errs(base)
	sort.Slice(cands, func(i, j int) bool {
		_, a := errs(cands[i].r)
		_, b := errs(cands[j].r)
		return a < b
	})
	for _, voiceOn := range []bool{false, true} {
		for _, budget := range []int{0, 3, 6, 10, 15} {
			for _, c := range cands {
				if clean, _ := errs(c.r); c.v == voiceOn && clean <= baseClean+budget {
					fmt.Println(row(fmt.Sprintf("+%d voice=%v %+v", budget, voiceOn, c.o), c.r))
					break
				}
			}
		}
	}
}

func main() {
	step := flag.String("step", "score", "build | run | score")
	manifest := flag.String("manifest", "data/english-bench/open-asr/ami-wav/manifest.json", "AMI headset segments")
	out := flag.String("out", "data/bgvoice", "work directory")
	speakers := flag.Int("speakers", 12, "speakers")
	dicts := flag.Int("dicts", 2, "dictations per speaker")
	models := flag.String("models", filepath.Join(os.Getenv("HOME"), ".local/share/dictatr/models"), "model directory")
	threads := flag.Int("threads", 4, "recognizer threads")
	sweep := flag.Bool("sweep", false, "score: sweep thresholds")
	flag.Parse()
	switch *step {
	case "build":
		build(loadSegments(*manifest), *out, *speakers, *dicts)
	case "run":
		run(*out, *models, *threads)
	case "score":
		score(*out, *sweep)
	default:
		log.Fatalf("unknown step %q", *step)
	}
}
