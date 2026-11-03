// Package testset keeps opted-in dictations (audio plus transcripts) as a
// personal test set: audio/<id>.wav and one JSON line per sample in
// testset.jsonl.
package testset

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/paths"
)

// Index is the JSONL file inside a test-set directory.
const Index = "testset.jsonl"

// Record is one line of the index.
type Record struct {
	ID        string    `json:"id"`
	WAV       string    `json:"wav"`
	Created   time.Time `json:"created"`
	Seconds   float64   `json:"seconds"`
	Mode      string    `json:"mode"`
	Final     string    `json:"final"`
	Alternate string    `json:"alternate"`
	Pasted    string    `json:"pasted"`
	Reference string    `json:"reference"`
	Reviewed  bool      `json:"reviewed"`
}

// mu serializes index appends so concurrent saves never interleave lines.
var mu sync.Mutex

// NewID returns a unique, time-sortable ID such as 20261102-153012-ab12cd.
func NewID(t time.Time) string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	return t.Format("20060102-150405") + "-" + hex.EncodeToString(b[:])
}

// Save writes samples (16 kHz mono) to dir/audio/<id>.wav and appends rec to
// the index. Empty ID, WAV, Created and Seconds are filled in.
func Save(dir string, samples []float32, rec Record) error {
	if len(samples) == 0 {
		return errors.New("testset: no audio")
	}
	if rec.Created.IsZero() {
		rec.Created = time.Now()
	}
	rec.Created = rec.Created.Truncate(time.Second)
	if rec.ID == "" {
		rec.ID = NewID(rec.Created)
	}
	rec.WAV = "audio/" + rec.ID + ".wav"
	rec.Seconds = float64(len(samples)) / audio.SampleRate
	if err := paths.PrivateDir(dir); err != nil {
		return err
	}
	if err := paths.PrivateDir(filepath.Join(dir, "audio")); err != nil {
		return err
	}
	wav := filepath.Join(dir, filepath.FromSlash(rec.WAV))
	if err := audio.WriteWAV(wav, samples, audio.SampleRate); err != nil {
		return err
	}
	line, err := json.Marshal(rec)
	if err != nil {
		os.Remove(wav)
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	f, err := os.OpenFile(filepath.Join(dir, Index), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		os.Remove(wav)
		return err
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		f.Close()
		os.Remove(wav)
		return err
	}
	return f.Close()
}
