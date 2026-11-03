package testset

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
)

func readIndex(t *testing.T, dir string) []Record {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, Index))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []Record
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r Record
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatalf("bad line %q: %v", sc.Text(), err)
		}
		out = append(out, r)
	}
	return out
}

func TestSaveWritesWAVAndLine(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "testset")
	samples := []float32{0, 0.5, -0.5, 1, -1}
	created := time.Date(2026, 11, 2, 15, 30, 12, 0, time.UTC)
	rec := Record{Created: created, Mode: "dictation", Final: "hello world", Alternate: "hello word", Pasted: "Hello world."}
	if err := Save(dir, samples, rec); err != nil {
		t.Fatal(err)
	}
	recs := readIndex(t, dir)
	if len(recs) != 1 {
		t.Fatalf("lines = %d", len(recs))
	}
	r := recs[0]
	if r.ID[:15] != "20261102-153012" || r.WAV != "audio/"+r.ID+".wav" || r.Final != "hello world" ||
		r.Alternate != "hello word" || r.Pasted != "Hello world." || r.Reference != "" || r.Reviewed ||
		!r.Created.Equal(created) || r.Mode != "dictation" {
		t.Fatalf("record = %+v", r)
	}
	if r.Seconds != float64(len(samples))/audio.SampleRate {
		t.Fatalf("seconds = %v", r.Seconds)
	}
	// The raw line carries every contract field, including empty ones.
	raw, _ := os.ReadFile(filepath.Join(dir, Index))
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"id", "wav", "created", "seconds", "mode", "final", "alternate", "pasted", "reference", "reviewed"} {
		if _, ok := m[k]; !ok {
			t.Errorf("missing %q", k)
		}
	}
	wav := filepath.Join(dir, r.WAV)
	got, rate, err := audio.ReadWAV(wav)
	if err != nil {
		t.Fatal(err)
	}
	if rate != 16000 || len(got) != len(samples) {
		t.Fatalf("rate=%d n=%d", rate, len(got))
	}
	for i := range samples {
		if d := got[i] - samples[i]; d > 1e-3 || d < -1e-3 {
			t.Fatalf("sample %d = %v want %v", i, got[i], samples[i])
		}
	}
	data, _ := os.ReadFile(wav)
	if len(data) != 44+2*len(samples) || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		t.Fatalf("header: %q len %d", data[:12], len(data))
	}
	for p, want := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, "audio"): 0o700, wav: 0o600, filepath.Join(dir, Index): 0o600} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != want {
			t.Errorf("%s mode %v want %v", p, info.Mode().Perm(), want)
		}
	}
}

func TestSaveRejectsEmptyAudio(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, nil, Record{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := os.Stat(filepath.Join(dir, Index)); !os.IsNotExist(err) {
		t.Fatal("index written for empty audio")
	}
}

func TestSaveConcurrent(t *testing.T) {
	dir := t.TempDir()
	const n = 32
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Save(dir, make([]float32, 160), Record{Mode: "dictation", Final: "x"}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	recs := readIndex(t, dir)
	if len(recs) != n {
		t.Fatalf("lines = %d", len(recs))
	}
	ids := map[string]bool{}
	for _, r := range recs {
		if ids[r.ID] {
			t.Fatalf("duplicate id %s", r.ID)
		}
		ids[r.ID] = true
		if _, err := os.Stat(filepath.Join(dir, r.WAV)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestIDsSortByTime(t *testing.T) {
	t0 := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	ids := []string{NewID(t0.Add(time.Hour)), NewID(t0), NewID(t0.Add(time.Second))}
	sort.Strings(ids)
	if ids[0][:15] != "20260102-030405" || ids[2][:15] != "20260102-040405" {
		t.Fatalf("order %v", ids)
	}
}
