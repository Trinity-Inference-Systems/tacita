// Package aec removes the other side of a call from a meeting's microphone
// recording. The microphone hears the call through the speakers; the
// system audio recorded beside it is that call exactly, so an echo
// canceller with the system audio as its reference subtracts it, as call
// apps do with what they play. Meetings are processed after they end, so
// the reference can be lined up with the echo over the whole recording.
package aec

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"gitlab.com/integral-inference/tacita/internal/audio"
)

// ErrCancelled reports that the caller gave up before cancellation ended.
var ErrCancelled = errors.New("echo cancellation cancelled")

// Installed reports whether dir holds the model.
func Installed(dir string) bool {
	for _, f := range Files {
		if info, err := os.Stat(filepath.Join(dir, f)); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return false
		}
	}
	return true
}

// Canceller removes a reference's echo from a recording.
type Canceller struct {
	Dir     string // model directory
	Threads int    // stretches processed at once
}

// The canceller runs only where the call plays, plus the room's echo tail;
// elsewhere the microphone is passed through untouched, so the local
// speaker's words lose nothing to the network when no echo is possible.
const (
	activityFrame = audio.SampleRate / 50    // 20 ms
	activityRMS   = 1.8e-3                   // -55 dBFS
	echoTail      = audio.SampleRate * 2 / 5 // 400 ms after the call stops
	warmUp        = audio.SampleRate         // run in before each stretch
	maxStretch    = 30 * audio.SampleRate    // longer stretches split for parallelism
	crossfade     = audio.SampleRate / 100   // 10 ms
)

// Cancel returns mic without sys's echo. Both recordings share one
// timeline. Where sys holds nothing the microphone heard (headphones, a
// silent call), mic comes back unchanged.
func (c *Canceller) Cancel(mic, sys []float32, cancelled func() bool) ([]float32, error) {
	out := append([]float32(nil), mic...)
	n := min(len(mic), len(sys))
	delays := echoDelays(mic[:n], sys[:n])
	if len(delays) == 0 {
		return out, nil
	}
	ref := alignedReference(sys, delays, n)
	jobs := stretches(ref)
	if len(jobs) == 0 {
		return out, nil
	}
	work := make(chan stretch)
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs error
	)
	for range max(1, min(c.Threads, len(jobs))) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m, err := newDTLN(c.Dir)
			if err != nil {
				mu.Lock()
				errs = errors.Join(errs, err)
				mu.Unlock()
				for range work {
				}
				return
			}
			defer m.close()
			for j := range work {
				if cancelled() {
					continue
				}
				from := max(0, j.start-warmUp)
				y, err := m.run(mic[from:j.end], ref[from:j.end])
				if err != nil {
					mu.Lock()
					errs = errors.Join(errs, err)
					mu.Unlock()
					continue
				}
				splice(out, y[j.start-from:], j)
			}
		}()
	}
	for _, j := range jobs {
		work <- j
	}
	close(work)
	wg.Wait()
	if cancelled() {
		return nil, ErrCancelled
	}
	return out, errs
}

// stretch is a range [start, end) the canceller processes; first and last
// mark the ends of a run of the call, where the output blends with the
// untouched microphone.
type stretch struct {
	start, end  int
	first, last bool
}

// stretches returns where ref plays, widened by the echo tail and split to
// at most maxStretch.
func stretches(ref []float32) []stretch {
	var spans [][2]int
	for i := 0; i+activityFrame <= len(ref); i += activityFrame {
		if rmsOf(ref[i:i+activityFrame]) < activityRMS {
			continue
		}
		s, e := max(0, i-2*activityFrame), min(len(ref), i+activityFrame+echoTail)
		if k := len(spans) - 1; k >= 0 && s <= spans[k][1] {
			spans[k][1] = e
		} else {
			spans = append(spans, [2]int{s, e})
		}
	}
	var out []stretch
	for _, sp := range spans {
		for s := sp[0]; s < sp[1]; s += maxStretch {
			e := min(sp[1], s+maxStretch)
			out = append(out, stretch{start: s, end: e, first: s == sp[0], last: e == sp[1]})
		}
	}
	return out
}

// splice writes the canceller's output y over out[j.start:j.end], blending
// with the microphone at the ends of a run. Stretches never overlap, so
// concurrent splices touch distinct samples.
func splice(out, y []float32, j stretch) {
	n := len(y)
	for i, v := range y {
		w := float32(1)
		if j.first && i < crossfade {
			w = float32(i) / crossfade
		}
		if j.last && n-1-i < crossfade {
			w = min(w, float32(n-1-i)/crossfade)
		}
		out[j.start+i] = w*v + (1-w)*out[j.start+i]
	}
}
