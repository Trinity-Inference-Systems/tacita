package daemon

import (
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/config"
	"gitlab.com/integral-inference/dictatr/internal/testset"
)

// maxSaveAudio caps the audio kept for the personal test set; longer
// dictations are not saved, so an hour-long session cannot hold ~230 MB.
const maxSaveAudio = 5 * 60 * audio.SampleRate

// armSaveAudio starts collecting the whole dictation for the test set when
// the user opted in; pre is the pre-roll the recognizer also hears.
func (d *Daemon) armSaveAudio(pre [][]float32) {
	d.saveBuf, d.saveN, d.saveOver = nil, 0, false
	if d.smode != config.ModeDictation || !d.cfg().Dictation.SaveAudio {
		return
	}
	d.saveBuf = make([][]float32, 0, 64)
	for _, p := range pre {
		d.keepSaveAudio(p)
	}
}

// keepSaveAudio appends one block of session audio, if armed.
func (d *Daemon) keepSaveAudio(samples []float32) {
	if d.saveBuf == nil || d.saveOver {
		return
	}
	if d.saveN+len(samples) > maxSaveAudio {
		d.saveOver = true
		d.saveBuf = d.saveBuf[:0:0]
		d.log.Printf("test set: dictation longer than %d min; it will not be saved", maxSaveAudio/audio.SampleRate/60)
		return
	}
	d.saveBuf = append(d.saveBuf, samples)
	d.saveN += len(samples)
}

// takeSaveAudio returns the collected dictation (nil when not armed or over
// the cap) and releases the buffer.
func (d *Daemon) takeSaveAudio() []float32 {
	buf, over := d.saveBuf, d.saveOver
	d.saveBuf, d.saveN, d.saveOver = nil, 0, false
	if buf == nil || over {
		return nil
	}
	all := make([]float32, 0, d.saveN)
	for _, b := range buf {
		all = append(all, b...)
	}
	return all
}

// saveTestSample stores a finished dictation in the test set. It runs off
// the paste path; failures are only logged.
func (d *Daemon) saveTestSample(samples []float32, mode, final, alternate, pasted string) {
	if len(samples) == 0 {
		return
	}
	dir := d.cfg().TestsetPath()
	go func() {
		rec := testset.Record{Created: time.Now(), Mode: mode, Final: final, Alternate: alternate, Pasted: pasted}
		if err := testset.Save(dir, samples, rec); err != nil {
			d.log.Printf("test set: save failed (%v)", err)
			return
		}
		d.log.Printf("test set: saved %.1fs dictation", float64(len(samples))/audio.SampleRate)
	}()
}
