package daemon

import (
	"errors"

	"gitlab.com/integral-inference/tacita/internal/audio"
	"gitlab.com/integral-inference/tacita/internal/meeting"
	"gitlab.com/integral-inference/tacita/internal/transcript"
)

// systemChannel records and transcribes a meeting's system audio (the
// other side of a call) beside the microphone. It is kept separate, never
// mixed in: the microphone also hears the call through speakers, and
// meeting processing cancels that echo with this recording as the
// reference. Each microphone block pulls the same length of system audio,
// so both recordings share one timeline.
type systemChannel struct {
	src    SystemSource
	rec    *meeting.Recorder
	words  channelTranscript
	buf    []float32
	warned bool
}

// channelTranscript feeds one channel's audio to its transcript the way the
// microphone's turns are: a long silence pauses it, and each completed
// utterance lets it decode.
type channelTranscript struct {
	vad        VAD
	stream     *transcript.Stream
	quiet      int
	longPaused bool
}

func (c *channelTranscript) feed(samples []float32) {
	c.vad.Accept(samples)
	speech := c.vad.IsSpeech()
	c.stream.Append(samples, speech)
	if speech {
		c.quiet, c.longPaused = 0, false
	} else if c.quiet++; !c.longPaused && float64(c.quiet*len(samples))/audio.SampleRate >= longPause {
		c.stream.Pause(true)
		c.longPaused = true
	}
	for _, s := range c.vad.PopSegments() {
		if s >= 0.5 && !c.longPaused {
			c.stream.Pause(false)
			break
		}
	}
}

// systemTake is a finished system channel handed to meeting processing.
type systemTake struct {
	path   string
	stream *transcript.Stream
}

// openSystem starts the system channel for the meeting recorded by rec. A
// failure leaves the meeting microphone-only and says so.
func (d *Daemon) openSystem(rec *meeting.Recorder) {
	cfg := d.cfg()
	if !cfg.Meeting.SystemAudio {
		return
	}
	err := func() error {
		if d.opts.OpenSystem == nil || d.engines.SystemVAD == nil {
			return errors.New("not supported in this build")
		}
		if err := d.engines.Meeting.CheckEcho(); err != nil {
			return err
		}
		vad, err := d.engines.SystemVAD()
		if err != nil {
			return err
		}
		vad.Clear()
		src, err := d.opts.OpenSystem(cfg)
		if err != nil {
			return err
		}
		srec, err := meeting.NewSystemRecorder(rec)
		if err != nil {
			src.Close()
			return err
		}
		d.system = &systemChannel{src: src, rec: srec,
			words: channelTranscript{vad: vad, stream: transcript.New(d.decoder(), transcript.Options{})}}
		return nil
	}()
	if err != nil {
		d.log.Printf("system audio unavailable (%v); recording the microphone only", err)
		d.opts.Overlay.Show("System audio unavailable — microphone only", "warn")
	}
}

// listen records and transcribes the system audio for one microphone
// block of n samples and returns that audio, valid until the next call.
func (c *systemChannel) listen(n int) ([]float32, error) {
	if cap(c.buf) < n {
		c.buf = make([]float32, n)
	}
	samples := c.buf[:n]
	c.src.Pull(samples)
	if err := c.rec.Append(samples); err != nil {
		return nil, err
	}
	c.words.feed(samples)
	return samples, nil
}

// finish closes the recording and hands the channel on, or returns nil
// when the recording cannot be finalized (the microphone alone goes on).
func (c *systemChannel) finish(log Logger) *systemTake {
	c.src.Close()
	path, err := c.rec.Close()
	if err != nil {
		log.Printf("system audio not finalized (%v); kept %s", err, path)
		c.words.stream.Cancel()
		return nil
	}
	return &systemTake{path: path, stream: c.words.stream}
}

// discard drops the channel and its recording.
func (c *systemChannel) discard(log Logger) {
	c.src.Close()
	c.words.stream.Cancel()
	if err := c.rec.Discard(); err != nil {
		log.Printf("system audio discard failed (%v)", err)
	}
}

// transcribeRecording recognizes a finished recording's words, fed block by
// block as if it were being captured, with a voice detector of its own.
func (d *Daemon) transcribeRecording(samples []float32, cancelled func() bool) ([]transcript.Token, error) {
	vad, release, err := d.engines.RecordingVAD()
	if err != nil {
		return nil, err
	}
	defer release()
	c := channelTranscript{vad: vad, stream: transcript.New(d.decoder(), transcript.Options{})}
	for at := 0; at < len(samples); at += blockSamples {
		if cancelled() {
			c.stream.Cancel()
			return nil, transcript.ErrCancelled
		}
		c.feed(samples[at:min(at+blockSamples, len(samples))])
		c.stream.Idle()
	}
	return d.sessionTokens(c.stream)
}
