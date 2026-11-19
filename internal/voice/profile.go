// Package voice tells the person dictating apart from people talking near
// them. While a dictation records, a Tracker measures how loud each moment
// is and, with an enrolled voice Profile, how much it sounds like that
// person; afterwards Filter drops the words that came from someone else.
// Everything runs beside the capture, so finishing a dictation waits for at
// most one half-second voice check.
package voice

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Embedder computes a voice embedding.
type Embedder interface {
	Embed(samples []float32) ([]float32, error)
}

// Profile is an enrolled voice.
type Profile struct {
	Version   int       `json:"version"`
	Model     string    `json:"model"`     // speaker model file the embedding comes from
	Embedding []float32 `json:"embedding"` // unit-length mean of the setup clips
	Self      []float32 `json:"self"`      // each setup clip's similarity to the mean
	Level     float64   `json:"level_db"`  // median speech level during setup, dBFS
	Device    string    `json:"device"`    // microphone used for setup ("" = default)
	Created   time.Time `json:"created"`
}

const profileVersion = 1

// Load reads a profile; a missing file is (nil, nil).
func Load(path string) (*Profile, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var p Profile
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("voice profile %s: %w", path, err)
	}
	if p.Version != profileVersion || len(p.Embedding) == 0 {
		return nil, fmt.Errorf("voice profile %s is from another version; set it up again", path)
	}
	return &p, nil
}

// Save writes the profile privately (0600) and atomically.
func (p *Profile) Save(path string) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".voice-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Setup needs this much speech, cut into clips of clipSeconds.
const (
	minSetupSpeech = 12.0
	clipSeconds    = 3.0
)

// Enroll builds a profile from a recording of the person reading aloud.
// Pauses are cut out; the speech is split into clips whose embeddings are
// averaged, and each clip's similarity to the average is kept to show how
// consistent the voice was.
func Enroll(emb Embedder, samples []float32, model, device string) (*Profile, error) {
	// Speech is anything within 25 dB of the loudest frames: someone
	// reading barely pauses, so the quietest frames are speech too and
	// cannot serve as the room's floor.
	levels := frameLevels(samples)
	threshold := max(percentile(levels, 0.95)-25, -60)
	var speech, speechLevels []float32
	for i, l := range levels {
		if l > threshold {
			speech = append(speech, samples[i*frameSamples:(i+1)*frameSamples]...)
			speechLevels = append(speechLevels, l)
		}
	}
	if float64(len(speech))/sampleRate < minSetupSpeech {
		return nil, fmt.Errorf("heard %.0f s of speech; read for at least %.0f s", float64(len(speech))/sampleRate, minSetupSpeech)
	}
	clip := int(clipSeconds * sampleRate)
	var embs [][]float32
	for at := 0; at+clip <= len(speech); at += clip {
		e, err := emb.Embed(speech[at : at+clip])
		if err != nil {
			return nil, err
		}
		embs = append(embs, unit(e))
	}
	// A clip unlike the rest is someone else talking, a cough or noise:
	// leave it out of the voice. Too few consistent clips and the setup is
	// refused rather than saved as a voice that is not the speaker's.
	mean := meanUnit(embs)
	var good [][]float32
	for _, e := range embs {
		if dot(e, mean) >= minClipSimilarity {
			good = append(good, e)
		}
	}
	if len(good) < minSetupClips {
		return nil, errors.New("the recording did not sound like one voice throughout (someone else talking, or noise); try again somewhere quieter")
	}
	mean = meanUnit(good)
	self := make([]float32, len(good))
	for i, e := range good {
		self[i] = dot(e, mean)
	}
	return &Profile{Version: profileVersion, Model: filepath.Base(model), Embedding: mean, Self: self,
		Level: float64(percentile(speechLevels, 0.5)), Device: device, Created: time.Now().UTC()}, nil
}

// A setup clip below minClipSimilarity to the average is not the speaker;
// a setup needs minSetupClips that are. Clips of one reader score 0.7-0.9
// against their average (AMI headset speech).
const (
	minClipSimilarity = 0.6
	minSetupClips     = 4
)

func meanUnit(embs [][]float32) []float32 {
	mean := make([]float32, len(embs[0]))
	for _, e := range embs {
		for i, v := range e {
			mean[i] += v
		}
	}
	return unit(mean)
}

// Similarity is the cosine similarity of an embedding to the profile.
func (p *Profile) Similarity(e []float32) float32 { return dot(unit(e), p.Embedding) }

func unit(v []float32) []float32 {
	var n float64
	for _, x := range v {
		n += float64(x) * float64(x)
	}
	out := make([]float32, len(v))
	if n == 0 {
		return out
	}
	s := float32(1 / math.Sqrt(n))
	for i, x := range v {
		out[i] = x * s
	}
	return out
}

func dot(a, b []float32) float32 {
	var s float32
	for i := range min(len(a), len(b)) {
		s += a[i] * b[i]
	}
	return s
}

// percentile of xs (q in [0, 1]); xs is not modified.
func percentile(xs []float32, q float64) float32 {
	if len(xs) == 0 {
		return silenceDB
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	return s[min(len(s)-1, int(q*float64(len(s))))]
}
