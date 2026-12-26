package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gitlab.com/integral-inference/tacita/internal/transcript"
	"gitlab.com/integral-inference/tacita/internal/voice"
)

func TestFormatterCleanupAndPhonetics(t *testing.T) {
	f := newFormatter(
		`{"kubernetees":"Kubernetes","my email":"me@example.com"}`,
		`{"Tacita":"tah see tah, [T AA1 S IH0 T AH0]","Orthanc":"or thank"}`,
		`{"my address":"221B Baker Street, London"}`,
	)
	f.warm()

	all := fmtFiller | fmtNumbers | fmtEmoji | fmtCommands | fmtPhonetic | fmtSnippets

	// Exact vocabulary + filler + number formatting
	if got := f.format("Deploy, um, kubernetees with twenty three nodes.", all); got != "Deploy, Kubernetes with 23 nodes." && got != "Deploy Kubernetes with 23 nodes." {
		t.Fatalf("clean format = %q", got)
	}
	if got := f.format("Deploy um kubernetees with twenty three nodes.", all); got != "Deploy Kubernetes with 23 nodes." {
		t.Fatalf("clean format no-comma = %q", got)
	}
	// Phonetic known word via Sounds like hint ("or thank" -> "Orthanc")
	if got := f.format("Push the build to or thank right now.", all); !strings.Contains(got, "Orthanc") {
		t.Fatalf("phonetic word failed: %q", got)
	}
	// Snippet expansion (exact or ±2 words)
	if got := f.format("my address", all); got != "221B Baker Street, London" {
		t.Fatalf("snippet = %q", got)
	}
	// Spoken emoji + commands
	if got := f.format("Ship it thumbs up emoji new line thanks", all); !strings.Contains(got, "\U0001F44D") || !strings.Contains(got, "\n") {
		t.Fatalf("emoji/commands = %q", got)
	}
	// Raw mode leaves input untouched
	if got := f.format("Um, twenty three kubernetees", fmtRaw); got != "Um, twenty three kubernetees" {
		t.Fatalf("raw mode = %q", got)
	}
	// Schizo mode: lowercase, strips punctuation, keeps fillers removed + vocab/words
	if got := f.format("Um, Hello kubernetees!", fmtSchizo|fmtFiller|fmtPhonetic); got != "hello kubernetes" {
		t.Fatalf("schizo = %q", got)
	}
}

func TestCheckVocabularyWarnings(t *testing.T) {
	// Duplicate folded keys ("dont" vs "don't") and leading/trailing spaces should warn.
	raw := checkVocabularyJSON(`{"dont":"do not","don't":"cannot"," spaced ":"Spaced","":"empty"}`)
	var probs []string
	if err := json.Unmarshal([]byte(raw), &probs); err != nil {
		t.Fatalf("invalid json: %v (%s)", err, raw)
	}
	if len(probs) < 3 {
		t.Fatalf("expected >= 3 warnings, got %d: %v", len(probs), probs)
	}
	// Clean vocabulary -> empty JSON array
	clean := checkVocabularyJSON(`{"kubernetees":"Kubernetes"}`)
	if clean != "[]" {
		t.Fatalf("expected [], got %s", clean)
	}
}

func TestPolishPromptAndGuardKeepsCustomWords(t *testing.T) {
	f := newFormatter(`{"kubernetees":"Kubernetes"}`, `{"Tacita":"tah see tah","Orthanc":"or thank"}`, `{}`)
	promptJSON := f.polishPromptJSON("Deploy Tacita on Orthanc with Kubernetes.")
	var payload struct {
		System string `json:"system"`
		User   string `json:"user"`
	}
	if err := json.Unmarshal([]byte(promptJSON), &payload); err != nil {
		t.Fatalf("prompt json error: %v", err)
	}
	if !strings.Contains(payload.User, "Tacita") || !strings.Contains(payload.User, "Orthanc") || !strings.Contains(payload.User, "Kubernetes") {
		t.Fatalf("prompt missing preferred vocabulary: %s", payload.User)
	}

	cleaned := "Deploy Tacita on Orthanc.\nNext line."
	// Restores case on custom word if LLM lowercased it
	if got := f.polishGuard(cleaned, "Deploy tacita on orthanc.\nNext line."); got != cleaned {
		t.Fatalf("expected case restoration %q, got %q", cleaned, got)
	}
	// Rejects polish if LLM dropped a custom word completely
	if got := f.polishGuard(cleaned, "Deploy dictation on server.\nNext line."); got != cleaned {
		t.Fatalf("expected fallback when custom word lost, got %q", got)
	}
	// Rejects polish if LLM destroyed a spoken-command line break
	if got := f.polishGuard(cleaned, "Deploy Tacita on Orthanc. Next line."); got != cleaned {
		t.Fatalf("expected fallback when newline lost, got %q", got)
	}
	// Rejects code-shaped / runaway LLM hallucination
	if got := f.polishGuard(cleaned, "```python\nprint('hi')\n```"); got != cleaned {
		t.Fatalf("expected fallback on code block, got %q", got)
	}
	// Strips <think> blocks cleanly
	if got := f.polishGuard("Hello world", "<think>reasoning</think>\nHello, world."); got != "Hello, world." {
		t.Fatalf("expected think strip, got %q", got)
	}
}

func TestSmartInsertEdgeCases(t *testing.T) {
	f := newFormatter(`{}`, `{"Tacita":"","Orthanc":""}`, `{}`)
	cases := []struct {
		before, dictated string
		raw              bool
		want             string
	}{
		{"", "Hello world.", false, "Hello world."},
		{"Hello", "World", false, " world"},
		{"Hello ", "World", false, "world"},
		{"Hello.", "World", false, " World"},
		{"Hello. ", "World", false, "World"},
		{"(", "Hello", false, "Hello"},
		{"\"", "Hello", false, "Hello"},
		{"Check out", "Tacita", false, " Tacita"},
		{"Check out ", "I'm ready", false, "I'm ready"},
		{"Check out ", "I’ll go", false, "I’ll go"},
		{"Check out ", "API docs", false, "API docs"},
		{"Check out ", "iPhone 17", false, "iPhone 17"},
		{"Hello", ", right?", false, ", right?"},
		{"Hello", "... wait", false, "... wait"},
		{"Hello", "World", true, " World"},
		{"Hello\n", "New line", false, "New line"},
		{"Hello   ", "   ", false, ""},
	}
	for _, tc := range cases {
		if got := f.smartInsert(tc.before, tc.dictated, tc.raw); got != tc.want {
			t.Errorf("smartInsert(%q, %q, %v) = %q, want %q", tc.before, tc.dictated, tc.raw, got, tc.want)
		}
	}
}

func TestCrossPlatformGolden139Vectors(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "text", "testdata", "multilingual_cleanup_golden.json")
	rawBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read shared golden vectors: %v", err)
	}
	var suite struct {
		Count int `json:"count"`
		Cases []struct {
			ID           string            `json:"id"`
			Mode         string            `json:"mode"`
			Lang         string            `json:"lang"`
			Raw          string            `json:"raw"`
			BeforeCursor string            `json:"before_cursor"`
			Filler       bool              `json:"filler"`
			Commands     bool              `json:"commands"`
			Emoji        bool              `json:"emoji"`
			SnippetsOn   bool              `json:"snippets_on"`
			Words        map[string]string `json:"words"`
			Snippets     map[string]string `json:"snippets"`
			WantCleaned  string            `json:"want_cleaned"`
			WantInserted string            `json:"want_inserted"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(rawBytes, &suite); err != nil {
		t.Fatalf("parse shared golden vectors: %v", err)
	}
	if len(suite.Cases) < 200 {
		t.Fatalf("expected >= 200 golden vectors, got %d", len(suite.Cases))
	}
	for _, tc := range suite.Cases {
		vj, _ := json.Marshal(tc.Words)
		sj, _ := json.Marshal(tc.Snippets)
		f := newFormatter(string(vj), "{}", string(sj))
		var flags int32
		if tc.Filler {
			flags |= fmtFiller
		}
		if tc.Commands {
			flags |= fmtCommands
		}
		if tc.Emoji {
			flags |= fmtEmoji
		}
		if tc.SnippetsOn {
			flags |= fmtSnippets
		}
		switch tc.Mode {
		case "schizo":
			flags |= fmtSchizo
		case "raw":
			flags |= fmtRaw
		}
		gotClean := f.formatLang(tc.Raw, flags, tc.Lang)
		if gotClean != tc.WantCleaned {
			t.Errorf("[%s] formatLang(%q, lang=%q, mode=%q) = %q, want %q", tc.ID, tc.Raw, tc.Lang, tc.Mode, gotClean, tc.WantCleaned)
		}
		isRawInsert := tc.Mode == "raw" || tc.Mode == "schizo"
		gotIns := f.smartInsertLang(tc.BeforeCursor, gotClean, isRawInsert, tc.Lang)
		if gotIns != tc.WantInserted {
			t.Errorf("[%s] smartInsertLang(%q, %q, lang=%q) = %q, want %q", tc.ID, tc.BeforeCursor, gotClean, tc.Lang, gotIns, tc.WantInserted)
		}
	}
	t.Logf("Verified %d/%d shared cross-platform golden vectors in Go tacita-core", len(suite.Cases), len(suite.Cases))
}

func TestBackgroundVoiceFilterDropsQuietUnsureWords(t *testing.T) {
	// Synthesize 4 seconds of 16 kHz audio:
	// 0.0-2.5s: loud foreground speaker (amplitude 0.35, ~-9 dBFS)
	// 2.5-4.0s: quiet distant background speech (amplitude 0.02, ~-34 dBFS, 25 dB quieter)
	const sr = 16000
	loud := make([]float32, sr*25/10)
	for i := range loud {
		loud[i] = 0.35 * float32(math.Sin(float64(i)*0.1))
	}
	quiet := make([]float32, sr*15/10)
	for i := range quiet {
		quiet[i] = 0.02 * float32(math.Sin(float64(i)*0.1))
	}

	tr := voice.NewTracker(nil, nil)
	tr.Add(loud, true)
	tr.Add(quiet, true)
	tr.Flush()
	sess := tr.Wait()

	toks := []transcript.Token{
		{Text: " Please", Start: 0.2, LogProb: -0.05},
		{Text: " deploy", Start: 0.7, LogProb: -0.08},
		{Text: " the", Start: 1.2, LogProb: -0.04},
		{Text: " build", Start: 1.7, LogProb: -0.06},
		{Text: " today.", Start: 2.1, LogProb: -0.05},
		// Quiet + low-confidence background chatter -> MUST be dropped
		{Text: " coffee", Start: 3.1, LogProb: -1.8},
		{Text: " mug", Start: 3.6, LogProb: -2.1},
	}
	kept, _ := voice.Filter(toks, sess, voice.DefaultOptions)
	got := strings.TrimSpace(transcript.Text(kept))
	if got != "Please deploy the build today." {
		t.Fatalf("voice.Filter kept = %q, want foreground only", got)
	}
}

func TestNormalizeAndAudioLevelSafety(t *testing.T) {
	// Handles NaN/Inf/zero cleanly without panics or NaN outputs
	bad := []float32{0, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0.01, -0.01}
	normalizeAudioInPlace(bad)
	for i, v := range bad {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			t.Fatalf("bad sample[%d] = %v after normalize", i, v)
		}
	}
	var floor float32 = float32(math.NaN())
	lvl := speechGatedLevel(bad, &floor)
	if math.IsNaN(float64(lvl)) || lvl < 0 || lvl > 1 {
		t.Fatalf("invalid audio level %v", lvl)
	}
	if math.IsNaN(float64(floor)) || floor < 0 {
		t.Fatalf("invalid floor %v", floor)
	}
}

func TestStreamCancelBarrierNoCallbackAfterCancel(t *testing.T) {
	// Stress-test cancelling while an active decode is in-flight to verify
	// our cbMu barrier guarantees zero callbacks execute after Cancel returns.
	for iter := 0; iter < 20; iter++ {
		var afterCancel atomic.Bool
		var closed atomic.Bool
		cs := &coreStream{tracker: voice.NewTracker(nil, nil), filterBackground: true}
		inDecode := make(chan struct{}, 1)
		dec := func(samples []float32) ([]transcript.Token, error) {
			cs.cbMu.RLock()
			defer cs.cbMu.RUnlock()
			if cs.closed {
				return nil, transcript.ErrCancelled
			}
			select {
			case inDecode <- struct{}{}:
			default:
			}
			time.Sleep(5 * time.Millisecond)
			if closed.Load() {
				afterCancel.Store(true)
			}
			return []transcript.Token{{Text: " hello", Start: 0.1, LogProb: -0.1}}, nil
		}
		cs.stream = transcript.New(dec, transcript.Options{
			OnUpdate: func(toks []transcript.Token) {
				cs.cbMu.RLock()
				defer cs.cbMu.RUnlock()
				if cs.closed {
					return
				}
				if closed.Load() {
					afterCancel.Store(true)
				}
			},
		})
		audio := make([]float32, 16000)
		for i := range audio {
			audio[i] = 0.2
		}
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			cs.stream.Append(audio, true)
			cs.stream.Pause(false)
		}()
		select {
		case <-inDecode:
		case <-time.After(100 * time.Millisecond):
		}
		cs.stream.Cancel()
		cs.cbMu.Lock()
		cs.closed = true
		closed.Store(true)
		cs.cbMu.Unlock()
		wg.Wait()
		if afterCancel.Load() {
			t.Fatalf("callback executed after cancel barrier on iter %d", iter)
		}
	}
}

// --- Native Go Fuzz Targets ---

func FuzzFormat(f *testing.F) {
	f.Add("Um, deploy kubernetees with twenty three nodes thumbs up emoji new line.", int32(0x3F))
	f.Add("TENSECOND ORTHANK", int32(0x3F))
	f.Add("", int32(0))
	f.Add("my address", int32(fmtSnippets))
	f.Add("Hello, WORLD!!", int32(fmtSchizo|fmtFiller))
	f.Add("Raw text 123 \x00\xff", int32(fmtRaw))

	fm := newFormatter(
		`{"kubernetees":"Kubernetes"}`,
		`{"Tacita":"tah see tah","Orthanc":"or thank"}`,
		`{"my address":"221B Baker Street"}`,
	)
	f.Fuzz(func(t *testing.T, raw string, flags int32) {
		if len(raw) > 2048 {
			raw = raw[:2048]
		}
		_ = fm.format(raw, flags)
	})
}

func FuzzSmartInsert(f *testing.F) {
	f.Add("Hello", "World", false)
	f.Add("Hello. ", "World", false)
	f.Add("(", "Tacita", false)
	f.Add("", ", right?", false)
	f.Add("café ", "I'm ready", false)
	f.Add("foo", "API", true)

	fm := newFormatter(`{}`, `{"Tacita":""}`, `{}`)
	f.Fuzz(func(t *testing.T, before, dictated string, isRaw bool) {
		if len(before) > 512 {
			before = before[:512]
		}
		if len(dictated) > 512 {
			dictated = dictated[:512]
		}
		_ = fm.smartInsert(before, dictated, isRaw)
	})
}

func FuzzAudioLevel(f *testing.F) {
	f.Add([]byte{0, 0, 0, 0, 0, 0, 128, 63}, float32(0.001))
	f.Add([]byte{0xff, 0xff, 0xff, 0xff}, float32(-1.0))

	f.Fuzz(func(t *testing.T, raw []byte, initFloor float32) {
		n := min(len(raw)/4, 1024)
		samples := make([]float32, n)
		for i := 0; i < n; i++ {
			bits := uint32(raw[4*i]) | uint32(raw[4*i+1])<<8 | uint32(raw[4*i+2])<<16 | uint32(raw[4*i+3])<<24
			samples[i] = math.Float32frombits(bits)
		}
		fl := initFloor
		lvl := speechGatedLevel(samples, &fl)
		if math.IsNaN(float64(lvl)) || lvl < 0 || lvl > 1 {
			t.Fatalf("out-of-range level %v", lvl)
		}
		normalizeAudioInPlace(samples)
		for i, s := range samples {
			if math.IsNaN(float64(s)) || math.IsInf(float64(s), 0) {
				t.Fatalf("non-finite sample[%d]=%v", i, s)
			}
		}
	})
}

func FuzzPolishGuard(f *testing.F) {
	f.Add("Deploy Tacita on Orthanc.\nNext line.", "Deploy tacita on orthanc.\nNext line.")
	f.Add("Hello world", "<think>hmm</think>Hello, world.")
	f.Add("Short", strings.Repeat("A", 500))

	fm := newFormatter(`{"kubernetees":"Kubernetes"}`, `{"Tacita":"tah see tah","Orthanc":"or thank"}`, `{}`)
	f.Fuzz(func(t *testing.T, cleaned, rawPolished string) {
		if len(cleaned) > 1024 {
			cleaned = cleaned[:1024]
		}
		if len(rawPolished) > 2048 {
			rawPolished = rawPolished[:2048]
		}
		_ = fm.polishGuard(cleaned, rawPolished)
	})
}

func TestWO06LangpackIPAPhoneticAndCapitalsGuard(t *testing.T) {
	langpacksDir := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/langpacks"
	if _, err := os.Stat(langpacksDir + "/manifest.json"); err != nil {
		t.Skip("langpacks not present")
	}
	setLangpackDir(langpacksDir)
	defer setLangpackDir("")

	fm := newFormatter(`{}`, `{"Schengen":"","Kater":"","Tacita":"Tasse da","Харків":""}`, `{}`)

	// 1. German OOV rewrite ("Shengen" -> "Schengen"), real word ("Vater") protected, explicit hint ("Tasse da" -> "Tacita").
	gotDE := fm.formatLang("Wir testen Shengen und Vater mit Tasse da.", fmtPhonetic, "de")
	if gotDE != "Wir testen Schengen und Vater mit Tacita." {
		t.Fatalf("DE IPA format got %q", gotDE)
	}

	// 2. Ukrainian Cyrillic OOV rewrite ("Харкив" -> "Харків").
	gotUK := fm.formatLang("Поїзд прибуває в Харкив вранці.", fmtPhonetic, "uk")
	if gotUK != "Поїзд прибуває в Харків вранці." {
		t.Fatalf("UK IPA format got %q", gotUK)
	}

	// 3. German de.capitals smartInsert: noun stays capitalized, verb/adverb safely lowercased.
	if ins := fm.smartInsertLang("Ich sehe das", "Haus dort", false, "de"); ins != " Haus dort" {
		t.Fatalf("DE noun smartInsert got %q, want \" Haus dort\"", ins)
	}
	if ins := fm.smartInsertLang("Wir gehen", "Gestern los", false, "de"); ins != " gestern los" {
		t.Fatalf("DE adverb smartInsert got %q, want \" gestern los\"", ins)
	}

	// 4. French fr.capitals proper-noun retention mid-sentence ("Paris" stays capitalized).
	if ins := fm.smartInsertLang("Je vais à", "Paris demain", false, "fr"); ins != " Paris demain" {
		t.Fatalf("FR proper noun smartInsert got %q, want \" Paris demain\"", ins)
	}

	// 5. Evict and reload works cleanly without panic or race.
	evictLangpack("de")
	if ins := fm.smartInsertLang("Ich sehe das", "Projekt heute", false, "de"); ins != " Projekt heute" {
		t.Fatalf("DE noun smartInsert after evict got %q", ins)
	}

	// 6. Core-6 (zh, ja, ko, ar, el, vi) phonetic & homophone end-to-end verification in libtacita_core!
	fmC6 := newFormatter(`{}`, `{
		"黄根诚": "",
		"申根": "",
		"北": "",
		"Tacita": "tashita",
		"木": "",
		"타시타": "",
		"تاشيتا": "",
		"Θεσσαλονίκη": "",
		"Thăng Long": ""
	}`, `{}`)
	if got := fmC6.formatLang("请把合同发给黄根成先生，下周去深根出差。", fmtPhonetic, "zh"); got != "请把合同发给黄根诚先生，下周去申根出差。" {
		t.Fatalf("ZH homophone format got %q", got)
	}
	if got := fmC6.formatLang("请把杯子给我。", fmtPhonetic, "zh"); got != "请把杯子给我。" {
		t.Fatalf("ZH 1-char guard failed: %q", got)
	}
	if got := fmC6.formatLang("私はタシタを使っています。", fmtPhonetic, "ja"); got != "私はTacitaを使っています。" {
		t.Fatalf("JA homophone format got %q", got)
	}
	if got := fmC6.formatLang("오늘 도서관에서 타시토는 사용합니다.", fmtPhonetic, "ko"); got != "오늘 도서관에서 타시타는 사용합니다." {
		t.Fatalf("KO particle-preserving format got %q", got)
	}
	if got := fmC6.formatLang("نستخدم تاشيتة اليوم في والرياض.", fmtPhonetic, "ar"); got != "نستخدم تاشيتا اليوم في والرياض." {
		t.Fatalf("AR format got %q", got)
	}
	if got := fmC6.formatLang("Πάω στη Θεσαλονικι αύριο.", fmtPhonetic, "el"); got != "Πάω στη Θεσσαλονίκη αύριο." {
		t.Fatalf("EL format got %q", got)
	}
	if got := fmC6.formatLang("Tôi dùng Takita hôm nay.", fmtPhonetic, "vi"); got != "Tôi dùng Tacita hôm nay." {
		t.Fatalf("VI OOV format got %q", got)
	}
	if got := fmC6.formatLang("Tôi đến Thang Long hôm nay.", fmtPhonetic, "vi"); got != "Tôi đến Thang Long hôm nay." {
		t.Fatalf("VI dict guard should protect real syllables 'thang' + 'long' without hint, got %q", got)
	}
	evictLangpack("zh")
	evictLangpack("ja")
}
