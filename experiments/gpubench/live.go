//go:build linux

package main

import (
	"fmt"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/speech"
)

// live feeds the streaming preview recognizer each item's audio in the
// daemon's 100 ms capture blocks, paced at speed x real time, and flushes
// it with the daemon's 1 s tail. It reports the CPU the process spends per
// second of audio while feeding (decode plus whatever ONNX Runtime's
// threads burn between blocks), the time to decode one block, and the CPU
// used while nothing is fed afterwards.
func live(dir string, opts speech.EngineOptions, items []item, speed float64, repeat int) {
	t0 := time.Now()
	s, err := speech.NewStreamingWith(dir, opts)
	if err != nil {
		panic(err)
	}
	defer s.Close()
	fmt.Printf("engine=sherpa-streaming model=%s threads=%d spin=%v mempattern=%v load=%.2fs rss-after-load=%s\n",
		dir, opts.Threads, opts.Spinning, opts.MemPattern, time.Since(t0).Seconds(), memStatus())
	audio := clips(items, 0)
	var block []float64
	var sec float64
	cpu0, wall0 := cpuTime(), time.Now()
	for range repeat {
		for _, a := range audio {
			s.NewStream()
			p := pace{time.Now(), speed}
			for pos := 0; pos+1600 <= len(a); pos += 1600 {
				p.wait(pos / 1600)
				t := time.Now()
				s.Accept(a[pos : pos+1600])
				block = append(block, time.Since(t).Seconds())
			}
			s.Finalize(1.0)
			sec += float64(len(a)) / rate
		}
	}
	cpu, wall := cpuTime()-cpu0, time.Since(wall0).Seconds()
	const idle = 5 * time.Second
	c := cpuTime()
	time.Sleep(idle)
	idleCores := (cpuTime() - c) / idle.Seconds()
	fmt.Printf("live n=%d audio=%.1fs wall=%.1fs block decode %s\n", len(items)*repeat, sec, wall, quantiles(block))
	fmt.Printf("cpu: %.1fs, %.3f CPU-s per audio-s while feeding (%.2f cores); %.3f cores idle afterwards; %s\n",
		cpu, cpu/sec, cpu/wall, idleCores, memStatus())
}
