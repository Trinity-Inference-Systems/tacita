// Package config loads, validates and edits ~/.config/tacita/config.toml.
//
// TOML sections mirror the structs below (e.g. [vad] threshold = 0.5). Missing
// keys keep their defaults; unknown keys are reported as warnings. Editing is
// comment-preserving: only the requested keys are rewritten (see Update).
package config

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"

	"gitlab.com/integral-inference/tacita/internal/paths"
	"gitlab.com/integral-inference/tacita/internal/text"
)

type VAD struct {
	Model              string  `toml:"model"`
	Threshold          float64 `toml:"threshold"`
	MinSilenceDuration float64 `toml:"min_silence_duration"` // ends a speech turn and prompts a transcript decode, not the session
	MaxSpeechDuration  float64 `toml:"max_speech_duration"`  // per-utterance ceiling
}

type KWS struct {
	// Enabled keeps the microphone open while idle to hear the wake phrase.
	// When false the microphone opens only for a session.
	Enabled    bool    `toml:"enabled"`
	ModelDir   string  `toml:"model_dir"`
	Chunk      string  `toml:"chunk"` // chunk-16 = 320 ms window, chunk-8 = 160 ms
	Score      float64 `toml:"score"`
	WakePhrase string  `toml:"wake_phrase"`
	EndPhrase  string  `toml:"end_phrase"`
	Threshold  float64 `toml:"threshold"`
}

type ASR struct {
	Streaming string `toml:"streaming"` // live preview model
	FinalEN   string `toml:"final_en"`  // authoritative transcript, decoded at pauses
	Threads   int    `toml:"threads"`
	// Engine runs the final recognizer: "auto" (transcribe.cpp: Metal on macOS,
	// Vulkan on Linux when available, CPU_REPACK SIMD otherwise; falls back to
	// sherpa-onnx if built without libtranscribe or the GGUF is not installed),
	// "metal" (require Metal), "vulkan" (require Vulkan), "cpu" (transcribe.cpp
	// CPU_REPACK), or "sherpa".
	Engine    string `toml:"engine"`
	FinalGGUF string `toml:"final_gguf"` // GGUF final model (UD-MXFP4-Q6 Hessian GPTQ)
	// Model selects the active ASR model profile: "en" (Parakeet Unified EN,
	// default) or "ultra" (Parakeet Ultra, 24 European languages).
	Model string `toml:"model"`
	// Language selects cleanup/formatting language when using a multilingual
	// model: "auto" (default automatic detection) or any of the 24 EU ISO-639-1 codes.
	Language string `toml:"language"`
	// Spinning lets ONNX Runtime's idle worker threads spin-wait between
	// operators. Off by default: on a Ryzen 7 8845H it cost 2.3 times the
	// CPU during dictation for 34 ms less p90 release-to-text.
	Spinning     bool    `toml:"spinning"`
	BlankPenalty float64 `toml:"blank_penalty"` // subtracted from the final model's blank score; 0 = off
}

type Audio struct {
	Device string `toml:"device"` // input device name; "" = system default
	// PreRoll keeps this much audio from before a key or click start, so
	// speech that began with the press is not clipped.
	PreRoll float64 `toml:"pre_roll"`
	// ReleaseTail keeps capturing this long after a push-to-talk release
	// or a stop, so a word still being spoken is not cut off. Up to 0.1 s
	// it only keeps the audio block the release arrived in.
	ReleaseTail float64 `toml:"release_tail"`
	// AdaptiveReleaseTail ends the release tail immediately once quiet and
	// extends up to MaxReleaseTail while trailing speech energy continues.
	AdaptiveReleaseTail bool `toml:"adaptive_release_tail"`
	// MaxReleaseTail caps adaptive post-release extension (seconds).
	MaxReleaseTail float64 `toml:"max_release_tail"`
}

type LLM struct {
	Endpoint  string `toml:"endpoint"` // OpenAI-compatible root, /v1 or chat URL; "" = off
	Model     string `toml:"model"`
	APIKeyEnv string `toml:"api_key_env"` // environment variable NAME, never the key
}

type Exec struct {
	AutoPaste  bool   `toml:"auto_paste"`  // paste at the cursor when finished; false copies only
	AutoSubmit string `toml:"auto_submit"` // "" | "enter" | "ctrl+enter"
	// YoloApps names focused-app substrings (e.g. "ghostty", "cursor") that
	// automatically press Enter after pasting following a cancellable pause.
	YoloApps []string `toml:"yolo_apps"`
	// YoloDelayMS is the cancellable pause before YOLO auto-Enter (milliseconds).
	YoloDelayMS int `toml:"yolo_delay_ms"`
}

type Polish struct {
	Deterministic bool   `toml:"deterministic"` // custom words, fillers, spacing, emoji
	Filler        bool   `toml:"filler"`
	Emoji         bool   `toml:"emoji"`
	Enabled       bool   `toml:"enabled"`      // optional LLM polish when [llm] is set
	CustomWords   string `toml:"custom_words"` // JSON {"misheard": "correct"}; "" = vocabulary.json
	Snippets      string `toml:"snippets"`     // JSON {"keyword": "exact text"}; "" = snippets.json
	// Phonetic corrects words that sound like a known word (the Words list
	// and the written forms in custom words) but were heard as something else.
	Phonetic bool   `toml:"phonetic"`
	Words    string `toml:"words"`    // JSON {"written form": "sounds like (optional)"}; "" = words.json
	Commands bool   `toml:"commands"` // spoken punctuation and layout ("new line", "comma")
	Numbers  bool   `toml:"numbers"`  // spelled-out multi-word numbers and years as digits
	// ClipboardPhrase splices system clipboard text verbatim when the user says
	// "my clipboard" (or "paste my clipboard").
	ClipboardPhrase bool `toml:"clipboard_phrase"`
	// SchizoPost pastes everything lowercase with no punctuation or
	// formatting: custom words and filler removal still apply; numbers,
	// emoji, spoken commands, snippets and AI polish do not.
	SchizoPost bool `toml:"schizo_post"`
}

type Turn struct {
	MaxSec    float64 `toml:"max_sec"`    // longest live-preview turn
	FrontDrop float64 `toml:"front_drop"` // wake-tail overlap dropped at stream open (s)
	TailS     float64 `toml:"tail_s"`     // streaming flush tail for the fallback transcript (s)
}

type Dictation struct {
	History     string  `toml:"history"`      // JSONL path; "" = data dir history.jsonl
	KeepHistory bool    `toml:"keep_history"` // record successful insertions
	RecoveryDir string  `toml:"recovery_dir"` // "" = data dir recovery/
	RecoveryTTL float64 `toml:"recovery_ttl"` // seconds a saved transcript stays recoverable
	SessionMaxS float64 `toml:"session_max_s"`
	// SaveAudio keeps each dictation's audio and transcripts in TestsetDir
	// so they can be corrected into a personal test set. Off by default.
	SaveAudio  bool   `toml:"save_audio"`
	TestsetDir string `toml:"testset_dir"` // "" = data dir testset/
	// FilterBackground leaves out words other people nearby said while
	// you dictated: quiet words the recognizer was unsure of and, with
	// your voice set up, words in another voice.
	FilterBackground bool `toml:"filter_background"`
	// ScreenContext boosts uncommon technical terms and proper nouns visible
	// in the focused window's title during each dictation.
	ScreenContext bool `toml:"screen_context"`
}

type Meeting struct {
	Mode              string `toml:"mode"` // dictation | meeting | collaborative
	SummaryEndpoint   string `toml:"summary_endpoint"`
	SummaryModel      string `toml:"summary_model"`
	SummaryAPIKeyEnv  string `toml:"summary_api_key_env"`
	SegmentationModel string `toml:"segmentation_model"`
	EmbeddingModel    string `toml:"embedding_model"`
	EchoModel         string `toml:"echo_model"` // removes the call from the microphone
	// SystemAudio also transcribes what the computer plays (the other
	// side of a call) in meeting notes, as its own channel.
	SystemAudio  bool   `toml:"system_audio"`
	SystemDevice string `toml:"system_device"` // "" = the default output
}

type UI struct {
	LivePreview  bool   `toml:"live_preview"`  // transient last-words caption beside the pill
	PreviewColor string `toml:"preview_color"` // "" = theme default
	Sounds       bool   `toml:"sounds"`
	Theme        string `toml:"theme"`       // dark | light | auto
	Accent       string `toml:"accent"`      // "gradient" (colored waveform), "" (monochrome) or #RRGGBB
	IdleHandle   bool   `toml:"idle_handle"` // show the small resting pill when idle
}

type Hotkeys struct {
	Push      string `toml:"push"` // start / finish
	Toggle    string `toml:"toggle"`
	Cancel    string `toml:"cancel"`
	PasteLast string `toml:"paste_last"` // paste the last delivered dictation again; "" = unbound
	Raw       string `toml:"raw"`        // dictate without cleanup, snippets or polish; "" = unbound
	// EscapeCancels grabs a bare Escape while a dictation records or
	// transcribes (macOS, Windows); Wayland desktops use Cancel instead.
	EscapeCancels bool `toml:"escape_cancels"`
	HoldToTalk    bool `toml:"hold_to_talk"` // holding push records until release
	FnHold        bool `toml:"fn_hold"`      // macOS: hold the fn (🌐) key to dictate
}

type Overlay struct {
	Enabled bool `toml:"enabled"`
}

// Config is the complete tacita configuration.
type Config struct {
	VAD       VAD       `toml:"vad"`
	KWS       KWS       `toml:"kws"`
	ASR       ASR       `toml:"asr"`
	Audio     Audio     `toml:"audio"`
	LLM       LLM       `toml:"llm"`
	Exec      Exec      `toml:"exec"`
	Polish    Polish    `toml:"polish"`
	Turn      Turn      `toml:"turn"`
	Dictation Dictation `toml:"dictation"`
	Meeting   Meeting   `toml:"meeting"`
	UI        UI        `toml:"ui"`
	Hotkeys   Hotkeys   `toml:"hotkeys"`
	Overlay   Overlay   `toml:"overlay"`

	// Warnings lists ignored unknown keys from the loaded file.
	Warnings []string `toml:"-"`
}

const (
	ModeDictation     = "dictation"
	ModeMeeting       = "meeting"
	ModeCollaborative = "collaborative"
)

// AccentGradient is the default ui.accent: a colored waveform.
const AccentGradient = "gradient"
const (
	defaultFinalENModel = "models/parakeet-unified-en-0.6b-int8-pw"
	// previousFinalENModel is sherpa-onnx's own int8 export of the same
	// model, the default until the per-channel re-quantization replaced it.
	previousFinalENModel = "models/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"
	legacyFinalENModel   = "models/sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8"
	defaultFinalGGUF     = "models/parakeet-unified-en-0.6b-ud-mxfp4-q6-gptq/parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ-d10.gguf"
	defaultUltraGGUF     = "models/parakeet-ultra-ud-mxfp4-q6-gptq/parakeet-ultra-UD-MXFP4-Q6-GPTQ-d10.gguf"
	defaultCohereGGUF    = "models/cohere-transcribe-2.0-nano-ud-mxfp4-q6-gptq/cohere-transcribe-2.0-nano-UD-MXFP4-Q6-GPTQ.gguf"
	previousFinalGGUF    = "models/parakeet-unified-en-0.6b-gguf/parakeet-unified-en-0.6b-Q8_0.gguf"
)

// Speech model profile identifiers (asr.model).
const (
	ModelEN     = "en"
	ModelUltra  = "ultra"
	ModelCohere = "cohere"
)

func isCoherePrimaryLanguage(lang string) bool {
	switch lang {
	case "zh", "ja", "ko", "vi", "ar", "el":
		return true
	default:
		return false
	}
}

// RecommendedModelForLanguage maps a chosen dictation language to the best speech model:
// - "en" (including en-US/en-GB/etc.) -> ModelEN (Parakeet English)
// - "zh", "ja", "ko", "vi", "ar", "el" -> ModelCohere (Cohere Asia & MENA)
// - "auto" or any of the 23 non-EN European languages -> ModelUltra (Parakeet European)
func RecommendedModelForLanguage(lang string) string {
	norm := text.NormalizeLanguageCode(lang)
	if norm == "en" {
		return ModelEN
	}
	if isCoherePrimaryLanguage(norm) {
		return ModelCohere
	}
	return ModelUltra
}

// IsCohereModel reports whether the configured ASR model is Cohere Asia & MENA.
func (c *Config) IsCohereModel() bool {
	return c.ASR.Model == ModelCohere || strings.Contains(strings.ToLower(c.ASR.FinalGGUF), "cohere")
}

// IsMultilingualModel reports whether the configured ASR model is multilingual
// (Parakeet European or Cohere Asia & MENA).
func (c *Config) IsMultilingualModel() bool {
	return c.ASR.Model == ModelUltra || c.IsCohereModel() || strings.Contains(strings.ToLower(c.ASR.FinalGGUF), "ultra")
}

// EffectiveFinalGGUF returns the configured GGUF path, resolving asr.model="ultra"
// or "cohere" to their default GGUF paths when asr.final_gguf was not explicitly overridden.
func (c *Config) EffectiveFinalGGUF() string {
	if c.ASR.FinalGGUF == "" || c.ASR.FinalGGUF == defaultFinalGGUF {
		switch c.ASR.Model {
		case ModelUltra:
			return defaultUltraGGUF
		case ModelCohere:
			return defaultCohereGGUF
		}
	}
	return c.ASR.FinalGGUF
}

// EffectiveLanguage returns the language routing preference ("en" for single-language
// EN model, or "auto" / pinned 24-EU code when Parakeet Ultra is active).
func (c *Config) EffectiveLanguage() string {
	if !c.IsMultilingualModel() {
		return "en"
	}
	return text.NormalizeLanguageCode(c.ASR.Language)
}

// FinalENFallback names the model to use while the default final model is
// not installed yet: the previous default, which an update leaves on disk
// until `tacita models install` fetches the new one. "" for any other
// final model.
func (c *Config) FinalENFallback() string {
	if c.ASR.FinalEN != defaultFinalENModel {
		return ""
	}
	return previousFinalENModel
}

// Final recognizer engines (asr.engine).
const (
	EngineAuto   = "auto"
	EngineMetal  = "metal"
	EngineVulkan = "vulkan"
	EngineCPU    = "cpu"
	EngineSherpa = "sherpa"
)

// MaxPreRoll is the longest pre-roll the daemon keeps buffered before a start.
const MaxPreRoll = 1.0

// Default returns the built-in configuration.
func Default() *Config {
	return &Config{
		VAD: VAD{Model: "models/silero_vad_v5.onnx", Threshold: 0.5,
			MinSilenceDuration: 0.5, MaxSpeechDuration: 20},
		KWS: KWS{Enabled: true, ModelDir: "models/sherpa-onnx-kws-zipformer-zh-en-3M-2025-12-20",
			Chunk: "chunk-16", Score: 1.0, WakePhrase: "hey voice", EndPhrase: "voice send",
			Threshold: 0.25},
		ASR: ASR{
			Streaming: "models/sherpa-onnx-x-asr-480ms-streaming-zipformer-transducer-zh-en-int8-2026-06-05",
			FinalEN:   defaultFinalENModel,
			Threads:   4,
			Engine:    EngineAuto,
			FinalGGUF: defaultFinalGGUF,
			Model:     ModelEN,
			Language:  "en"},
		Audio: Audio{PreRoll: 0.4, ReleaseTail: 0.1, AdaptiveReleaseTail: true, MaxReleaseTail: 0.35},
		Polish: Polish{Deterministic: true, Filler: true, Emoji: true, Enabled: true, Phonetic: true,
			Numbers: true, ClipboardPhrase: true},
		Exec:      Exec{AutoPaste: true, YoloDelayMS: 600},
		Turn:      Turn{MaxSec: 20, FrontDrop: 0.1, TailS: 1.0},
		Dictation: Dictation{KeepHistory: true, RecoveryTTL: 86400, SessionMaxS: 3600, FilterBackground: true, ScreenContext: true},
		Meeting: Meeting{Mode: ModeDictation,
			SegmentationModel: "models/sherpa-onnx-pyannote-segmentation-3-0/model.int8.onnx",
			EmbeddingModel:    "models/nemo_en_titanet_small.onnx",
			EchoModel:         "models/dtln-aec-128"},
		UI: UI{LivePreview: true, Sounds: true, Theme: "dark", Accent: AccentGradient, IdleHandle: true},
		Hotkeys: Hotkeys{Push: "ctrl+alt+space", Toggle: "ctrl+alt+t", Cancel: "ctrl+alt+x",
			PasteLast: "ctrl+alt+v", EscapeCancels: true, HoldToTalk: true, FnHold: true},
		Overlay: Overlay{Enabled: true},
	}
}

// Load reads path (paths.ConfigFile() when empty). A missing file yields the
// defaults. Type errors and invalid values are returned as errors.
func Load(file string) (*Config, error) {
	if file == "" {
		file = paths.ConfigFile()
	}
	cfg := Default()
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	if err := cfg.decode(string(data)); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return cfg, nil
}

// Parse decodes TOML text over the defaults and validates it.
func Parse(text string) (*Config, error) {
	cfg := Default()
	if err := cfg.decode(text); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) decode(text string) error {
	md, err := toml.Decode(text, c)
	if err != nil {
		return err
	}
	// Earlier paths were built-in values, not user-selectable settings.
	// Migrate only those exact values so custom model directories remain
	// untouched.
	if c.ASR.FinalEN == legacyFinalENModel || c.ASR.FinalEN == previousFinalENModel {
		c.ASR.FinalEN = defaultFinalENModel
	}
	if c.ASR.FinalGGUF == previousFinalGGUF {
		c.ASR.FinalGGUF = defaultFinalGGUF
	}
	// Language-first auto-routing: when asr.language is explicitly set without pinning
	// asr.model, route English -> Parakeet English and any EU language / "auto" -> Parakeet European.
	if md.IsDefined("asr", "language") && !md.IsDefined("asr", "model") {
		c.ASR.Model = RecommendedModelForLanguage(c.ASR.Language)
	}
	// paste_last arrived after people chose their shortcuts: a default that
	// collides with one of theirs stays unbound instead of invalidating the file.
	if !md.IsDefined("hotkeys", "paste_last") && c.Hotkeys.PasteLast != "" {
		probe := c.Hotkeys
		probe.PasteLast = ""
		if parsed, err := probe.Parse(); err == nil {
			if pl, err := ParseHotkey(c.Hotkeys.PasteLast); err == nil && parsed.uses(pl) {
				c.Hotkeys.PasteLast = ""
				c.Warnings = append(c.Warnings, "hotkeys.paste_last left unbound: its default "+pl.String()+" is already in use")
			}
		}
	}
	for _, key := range md.Undecoded() {
		c.Warnings = append(c.Warnings, fmt.Sprintf("ignored unknown setting %s", key.String()))
	}
	return c.Validate()
}

var (
	envName  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func positiveSeconds(name string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return fmt.Errorf("%s must be a finite positive number of seconds", name)
	}
	return nil
}

func inRange(name string, v, lo, hi float64) error {
	if math.IsNaN(v) || v < lo || v > hi {
		return fmt.Errorf("%s must be between %g and %g", name, lo, hi)
	}
	return nil
}

// ValidateEndpoint accepts an HTTP(S) base URL without credentials, query or fragment.
func ValidateEndpoint(name, raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return fmt.Errorf("%s must be an HTTP(S) base URL without credentials", name)
	}
	return nil
}

// ValidatePreviewColor accepts #RRGGBB or empty for the theme default.
func ValidatePreviewColor(v string) error {
	if v != "" && !hexColor.MatchString(v) {
		return errors.New("ui.preview_color must be #RRGGBB or empty for the default")
	}
	return nil
}

// Validate checks every value that could make the daemon misbehave.
func (c *Config) Validate() error {
	var errs []error
	add := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	add(inRange("vad.threshold", c.VAD.Threshold, 0.01, 0.99))
	add(positiveSeconds("vad.min_silence_duration", c.VAD.MinSilenceDuration))
	add(positiveSeconds("vad.max_speech_duration", c.VAD.MaxSpeechDuration))
	if c.KWS.Chunk != "chunk-16" && c.KWS.Chunk != "chunk-8" {
		add(errors.New("kws.chunk must be chunk-16 or chunk-8"))
	}
	add(inRange("kws.score", c.KWS.Score, 0.01, 10))
	add(inRange("kws.threshold", c.KWS.Threshold, 0.01, 0.99))
	if strings.TrimSpace(c.KWS.WakePhrase) == "" {
		add(errors.New("kws.wake_phrase must be a nonempty phrase"))
	}
	if strings.TrimSpace(c.KWS.EndPhrase) == "" {
		add(errors.New("kws.end_phrase must be a nonempty phrase"))
	}
	if c.ASR.Threads < 1 || c.ASR.Threads > 64 {
		add(errors.New("asr.threads must be between 1 and 64"))
	}
	switch c.ASR.Engine {
	case EngineAuto, EngineMetal, EngineVulkan, EngineCPU, EngineSherpa:
	default:
		add(fmt.Errorf("asr.engine must be %q, %q, %q, %q or %q", EngineAuto, EngineMetal, EngineVulkan, EngineCPU, EngineSherpa))
	}
	switch c.ASR.Model {
	case "", ModelEN, ModelUltra, ModelCohere:
	default:
		add(fmt.Errorf("asr.model must be %q, %q or %q", ModelEN, ModelUltra, ModelCohere))
	}
	if lang := strings.ToLower(strings.TrimSpace(c.ASR.Language)); lang != "" && lang != "auto" {
		base := strings.SplitN(strings.ReplaceAll(lang, "_", "-"), "-", 2)[0]
		if _, ok := text.Multilingual().LangByCode[base]; !ok {
			add(fmt.Errorf("asr.language %q is not \"auto\" or a supported language code", c.ASR.Language))
		}
	}
	add(inRange("asr.blank_penalty", c.ASR.BlankPenalty, 0, 5))
	add(inRange("audio.pre_roll", c.Audio.PreRoll, 0, MaxPreRoll))
	add(inRange("audio.release_tail", c.Audio.ReleaseTail, 0, 0.5))
	add(inRange("audio.max_release_tail", c.Audio.MaxReleaseTail, 0, 1.0))
	add(ValidateEndpoint("llm.endpoint", c.LLM.Endpoint))
	if c.LLM.APIKeyEnv != "" && !envName.MatchString(c.LLM.APIKeyEnv) {
		add(errors.New("llm.api_key_env must name an environment variable"))
	}
	switch c.Exec.AutoSubmit {
	case "", "enter", "ctrl+enter":
	default:
		add(errors.New(`exec.auto_submit must be "", "enter" or "ctrl+enter"`))
	}
	if c.Exec.YoloDelayMS < 0 || c.Exec.YoloDelayMS > 5000 {
		add(errors.New("exec.yolo_delay_ms must be between 0 and 5000"))
	}
	add(positiveSeconds("turn.max_sec", c.Turn.MaxSec))
	if c.Turn.FrontDrop < 0 || c.Turn.FrontDrop > 1 {
		add(errors.New("turn.front_drop must be between 0 and 1 seconds"))
	}
	if c.Turn.TailS < 0 || c.Turn.TailS > 5 {
		add(errors.New("turn.tail_s must be between 0 and 5 seconds"))
	}
	add(positiveSeconds("dictation.session_max_s", c.Dictation.SessionMaxS))
	add(positiveSeconds("dictation.recovery_ttl", c.Dictation.RecoveryTTL))
	switch c.Meeting.Mode {
	case ModeDictation, ModeMeeting, ModeCollaborative:
	default:
		add(errors.New("meeting.mode must be 'dictation', 'meeting', or 'collaborative'"))
	}
	if c.Meeting.SummaryAPIKeyEnv != "" && !envName.MatchString(c.Meeting.SummaryAPIKeyEnv) {
		add(errors.New("meeting.summary_api_key_env must name an environment variable"))
	}
	add(ValidateEndpoint("meeting.summary_endpoint", c.Meeting.SummaryEndpoint))
	add(ValidatePreviewColor(c.UI.PreviewColor))
	if c.UI.Accent != "" && c.UI.Accent != AccentGradient && !hexColor.MatchString(c.UI.Accent) {
		add(errors.New(`ui.accent must be "gradient", #RRGGBB or empty for monochrome`))
	}
	switch c.UI.Theme {
	case "auto", "dark", "light":
	default:
		add(errors.New("ui.theme must be auto, dark or light"))
	}
	if _, err := c.Hotkeys.Parse(); err != nil {
		add(err)
	}
	return errors.Join(errs...)
}

// ParsedHotkeys holds the validated shortcuts. PasteLast and Raw are the
// zero Hotkey when unbound.
type ParsedHotkeys struct {
	Push, Toggle, Cancel, PasteLast, Raw Hotkey
}

func (p ParsedHotkeys) uses(h Hotkey) bool {
	for _, b := range []Hotkey{p.Push, p.Toggle, p.Cancel, p.PasteLast, p.Raw} {
		if b.Bound() && b == h {
			return true
		}
	}
	return false
}

// Parse validates the shortcuts and requires the bound ones to be distinct.
func (h Hotkeys) Parse() (ParsedHotkeys, error) {
	var out ParsedHotkeys
	for _, f := range []struct {
		name     string
		binding  string
		dst      *Hotkey
		optional bool
	}{{"push", h.Push, &out.Push, false}, {"toggle", h.Toggle, &out.Toggle, false},
		{"cancel", h.Cancel, &out.Cancel, false}, {"paste_last", h.PasteLast, &out.PasteLast, true},
		{"raw", h.Raw, &out.Raw, true}} {
		if f.optional && strings.TrimSpace(f.binding) == "" {
			continue
		}
		hk, err := ParseHotkey(f.binding)
		if err != nil {
			return out, fmt.Errorf("hotkeys.%s: %w", f.name, err)
		}
		if out.uses(hk) {
			return out, errors.New("each shortcut must be distinct")
		}
		*f.dst = hk
	}
	return out, nil
}

// Resolve maps a configured path to a filesystem path. "models/..." resolves
// inside the user model directory; other relative paths resolve beside
// config.toml; absolute paths are used as given.
func (c *Config) Resolve(p string) (string, error) {
	if p == "" {
		return "", errors.New("empty path")
	}
	if filepath.IsAbs(p) {
		return p, nil
	}
	if strings.Contains(p, `\`) {
		return "", fmt.Errorf("expected a relative path with / separators, got %q", p)
	}
	clean := path.Clean(p)
	parts := strings.Split(clean, "/")
	for _, part := range parts {
		if part == ".." {
			return "", fmt.Errorf("path %q must not leave its root", p)
		}
	}
	if parts[0] == "models" {
		if len(parts) < 2 {
			return "", fmt.Errorf("expected a models/... path, got %q", p)
		}
		return filepath.Join(append([]string{paths.ModelsDir()}, parts[1:]...)...), nil
	}
	return filepath.Join(paths.ConfigDir(), filepath.FromSlash(clean)), nil
}

// MustResolve is Resolve for paths already validated at load time.
func (c *Config) MustResolve(p string) string {
	r, err := c.Resolve(p)
	if err != nil {
		return p
	}
	return r
}

// VocabularyPath returns the custom-word map file.
func (c *Config) VocabularyPath() string {
	if c.Polish.CustomWords == "" {
		return paths.VocabularyFile()
	}
	return c.MustResolve(c.Polish.CustomWords)
}

// SnippetsPath returns the snippet map file.
func (c *Config) SnippetsPath() string {
	if c.Polish.Snippets == "" {
		return paths.SnippetsFile()
	}
	return c.MustResolve(c.Polish.Snippets)
}

// WordsPath returns the known-words file used by phonetic matching.
func (c *Config) WordsPath() string {
	if c.Polish.Words == "" {
		return paths.WordsFile()
	}
	return c.MustResolve(c.Polish.Words)
}

// HistoryPath returns the dictation history file.
func (c *Config) HistoryPath() string {
	if c.Dictation.History == "" {
		return paths.HistoryFile()
	}
	return c.MustResolve(c.Dictation.History)
}

// RecoveryPath returns the recovery spool directory.
func (c *Config) RecoveryPath() string {
	if c.Dictation.RecoveryDir == "" {
		return paths.RecoveryDir()
	}
	return c.MustResolve(c.Dictation.RecoveryDir)
}

// TestsetPath returns the directory that keeps saved dictations.
func (c *Config) TestsetPath() string {
	if c.Dictation.TestsetDir == "" {
		return paths.TestsetDir()
	}
	return c.MustResolve(c.Dictation.TestsetDir)
}

// Clone returns a deep copy.
func (c *Config) Clone() *Config {
	cp := *c
	cp.Warnings = append([]string(nil), c.Warnings...)
	if c.Exec.YoloApps != nil {
		cp.Exec.YoloApps = append([]string(nil), c.Exec.YoloApps...)
	}
	return &cp
}
