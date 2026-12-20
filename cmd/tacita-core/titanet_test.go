package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gitlab.com/integral-inference/tacita/internal/speech"
	"gitlab.com/integral-inference/tacita/internal/transcript"
	"gitlab.com/integral-inference/tacita/internal/voice"
)

func loadTestWAV(t *testing.T, path string) []float32 {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("test wav unavailable: %v", err)
	}
	// Find "data" chunk cleanly instead of hardcoding 44 bytes.
	off := 12
	for off+8 <= len(b) {
		id := string(b[off : off+4])
		sz := int(binary.LittleEndian.Uint32(b[off+4 : off+8]))
		off += 8
		if id == "data" {
			end := min(len(b), off+sz)
			n := (end - off) / 2
			out := make([]float32, n)
			for i := 0; i < n; i++ {
				out[i] = float32(int16(binary.LittleEndian.Uint16(b[off+2*i:]))) / 32768.0
			}
			return out
		}
		off += sz
		if sz%2 == 1 {
			off++
		}
	}
	t.Fatalf("no data chunk in %s", path)
	return nil
}

func cosineSim(a, b []float32) float64 {
	var dot, na, nb float64
	for i := range min(len(a), len(b)) {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func TestTitanetParityWithDesktopSherpaAndSpeed(t *testing.T) {
	home, _ := os.UserHomeDir()
	modelPath := filepath.Join(home, ".local/share/tacita/models/nemo_en_titanet_small.onnx")
	if _, err := os.Stat(modelPath); err != nil {
		t.Skip("TitaNet ONNX model not installed locally")
	}
	wavPath := "/home/waffle/foundry/dictatr/data/mobile-phase0/curve/clip-2s.wav"
	samples := loadTestWAV(t, wavPath)

	t0 := time.Now()
	ours, err := loadTitanetFile(modelPath)
	if err != nil {
		t.Fatalf("loadTitanetFile: %v", err)
	}
	defer ours.Close()
	loadMs := time.Since(t0).Milliseconds()

	desktop, err := speech.NewSpeakerEmbedder(modelPath)
	if err != nil {
		t.Fatalf("NewSpeakerEmbedder: %v", err)
	}
	defer desktop.Close()

	// Warm + time 1.5s window (exact Tracker window size)
	win := samples
	if len(win) > 24000 {
		win = win[:24000]
	}
	_, err = ours.Embed(win)
	if err != nil {
		t.Fatalf("ours.Embed warmup: %v", err)
	}
	t1 := time.Now()
	got, err := ours.Embed(samples)
	if err != nil {
		t.Fatalf("ours.Embed: %v", err)
	}
	oursMs := float64(time.Since(t1).Microseconds()) / 1000.0

	t2 := time.Now()
	got15, err := ours.Embed(win)
	if err != nil {
		t.Fatalf("ours.Embed 1.5s: %v", err)
	}
	winMs := float64(time.Since(t2).Microseconds()) / 1000.0
	_ = got15

	ref, err := desktop.Embed(samples)
	if err != nil {
		t.Fatalf("desktop.Embed: %v", err)
	}
	cos := cosineSim(got, ref)
	t.Logf("TitaNet C parity vs Desktop sherpa-onnx: cosine=%.6f | load=%dms | 2.0s=%.1fms | 1.5s=%.1fms",
		cos, loadMs, oursMs, winMs)
	if cos < 0.9995 {
		t.Fatalf("parity too low: cosine=%.6f (want >= 0.9995)", cos)
	}

	// Safety check: NaN/Inf/short inputs never crash or return NaN
	bad := make([]float32, 8000)
	bad[10] = float32(math.NaN())
	bad[20] = float32(math.Inf(1))
	vec, err := ours.Embed(bad)
	if err != nil {
		t.Fatalf("Embed with NaN/Inf failed: %v", err)
	}
	for i, v := range vec {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			t.Fatalf("non-finite embedding[%d]=%v", i, v)
		}
	}
}

func TestLayerBEnrollAndBackgroundSpeakerDrop(t *testing.T) {
	home, _ := os.UserHomeDir()
	modelPath := filepath.Join(home, ".local/share/tacita/models/nemo_en_titanet_small.onnx")
	if _, err := os.Stat(modelPath); err != nil {
		t.Skip("TitaNet ONNX model not installed locally")
	}
	// Use two distinct real speakers from Desktop Tacita's actual bgvoice enrollment corpus.
	spkA := loadTestWAV(t, "/home/waffle/foundry/dictatr/data/bgvoice/enroll/FEE013.wav")
	spkB := loadTestWAV(t, "/home/waffle/foundry/dictatr/data/bgvoice/enroll/MTD012ME.wav")
	if len(spkA) < 16000*14 || len(spkB) < 16000*3 {
		t.Fatalf("unexpectedly short bgvoice enroll wavs: A=%d B=%d", len(spkA), len(spkB))
	}

	ours, err := loadTitanetFile(modelPath)
	if err != nil {
		t.Fatalf("loadTitanetFile: %v", err)
	}
	defer ours.Close()

	// Enroll speaker A using Desktop's exact voice.Enroll pipeline.
	raw := enrollVoiceJSON(ours, spkA, "nemo_en_titanet_small.onnx", "test-mic")
	var resp struct {
		OK       bool           `json:"ok"`
		Error    string         `json:"error"`
		Profile  *voice.Profile `json:"profile"`
		Clips    int            `json:"clips"`
		SelfMin  float32        `json:"self_min"`
		SelfMean float32        `json:"self_mean"`
	}
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("unmarshal enroll resp: %v (%s)", err, raw)
	}
	if !resp.OK || resp.Profile == nil {
		t.Fatalf("enroll failed: %s", resp.Error)
	}
	t.Logf("Enrolled speaker A: clips=%d self_min=%.3f self_mean=%.3f", resp.Clips, resp.SelfMin, resp.SelfMean)

	// Verify speaker A matches high and speaker B (if a different speaker) scores low.
	embA, _ := ours.Embed(spkA[:16000*3])
	embB, _ := ours.Embed(spkB[:16000*3])
	simA := resp.Profile.Similarity(embA)
	simB := resp.Profile.Similarity(embB)
	t.Logf("Similarity: speakerA=%.3f, speakerB=%.3f", simA, simB)
	if simA < 0.6 {
		t.Fatalf("expected enrolled speaker similarity >= 0.6, got %.3f", simA)
	}
	if simB >= 0.15 {
		t.Fatalf("expected different speaker similarity < 0.15 (SureNotYou), got %.3f", simB)
	}

	// Build a 6-second mixed session: 0..3s speaker A, 3..6s speaker B at EQUAL loudness!
	// Layer A alone CANNOT drop speaker B because loudness and confidence are high;
	// Layer B voiceprint MUST drop speaker B while keeping speaker A!
	tr := voice.NewTracker(ours, resp.Profile)
	tr.Unpaced()
	segA := spkA[:16000*3]
	segB := spkB[:16000*3]
	for off := 0; off < len(segA); off += 1600 {
		tr.Add(segA[off:min(len(segA), off+1600)], true)
	}
	for off := 0; off < len(segB); off += 1600 {
		tr.Add(segB[off:min(len(segB), off+1600)], true)
	}
	tr.Flush()
	sess := tr.Wait()

	toks := []transcript.Token{
		{Text: " Primary", Start: 0.5, LogProb: -0.05},
		{Text: " speaker", Start: 1.2, LogProb: -0.05},
		{Text: " talks.", Start: 2.0, LogProb: -0.05},
		// Equal loudness, high confidence, DIFFERENT voice -> Layer B MUST drop!
		{Text: " Intruder", Start: 4.3, LogProb: -0.05},
		{Text: " voice.", Start: 5.1, LogProb: -0.05},
	}
	kept, words := voice.Filter(toks, sess, voice.DefaultOptions)
	got := strings.TrimSpace(transcript.Text(kept))
	t.Logf("Layer B filtered words=%+v -> %q", words, got)
	if !strings.Contains(got, "Primary speaker talks.") || strings.Contains(got, "Intruder") {
		t.Fatalf("Layer B failed to separate speakers: got %q", got)
	}
}

func FuzzTitanetLoader(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x3a, 0x04, 0x2a, 0x02, 0x08, 0x01})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 65536 {
			data = data[:65536]
		}
		m, err := loadTitanetBytes(data)
		if err == nil && m != nil {
			m.Close()
		}
	})
}
