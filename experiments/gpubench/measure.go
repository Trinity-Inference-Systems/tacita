//go:build linux

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// cpuTime is the process's user plus system CPU time in seconds.
func cpuTime() float64 {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		panic(err)
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano()).Seconds()
}

// memStatus reports the peak and current resident set from
// /proc/self/status, split into anonymous memory and file pages (the
// memory-mapped GGUF weights count as file pages).
func memStatus() string {
	f, err := os.Open("/proc/self/status")
	if err != nil {
		return err.Error()
	}
	defer f.Close()
	v := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, val, ok := strings.Cut(sc.Text(), ":")
		if ok {
			v[k] = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(val), "kB"))
		}
	}
	mb := func(k string) string {
		n, _ := strconv.Atoi(v[k])
		return fmt.Sprintf("%dMB", n/1024)
	}
	return fmt.Sprintf("rss peak %s now %s (anon %s, file %s)", mb("VmHWM"), mb("VmRSS"), mb("RssAnon"), mb("RssFile"))
}

// gpuWatch samples this process's amdgpu buffer objects from its DRM file
// descriptors' fdinfo (drm-memory-vram and drm-memory-gtt) and keeps the
// peak of each. On the Radeon 780M "VRAM" is the 2 GB carve-out of system
// memory and GTT is ordinary system memory mapped for the GPU.
type gpuWatch struct{ vram, gtt atomic.Int64 }

var fdinfoKB = regexp.MustCompile(`(?m)^drm-memory-(vram|gtt):\s+(\d+) KiB`)

func watchGPU() *gpuWatch {
	g := &gpuWatch{}
	go func() {
		for {
			var vram, gtt int64
			files, _ := filepath.Glob("/proc/self/fdinfo/*")
			seen := map[string]bool{}
			for _, f := range files {
				b, err := os.ReadFile(f)
				if err != nil || !strings.Contains(string(b), "drm-driver:\tamdgpu") {
					continue
				}
				// Several descriptors can share one DRM client.
				id := regexp.MustCompile(`drm-client-id:\s+(\d+)`).FindString(string(b))
				if seen[id] {
					continue
				}
				seen[id] = true
				for _, m := range fdinfoKB.FindAllStringSubmatch(string(b), -1) {
					n, _ := strconv.ParseInt(m[2], 10, 64)
					if m[1] == "vram" {
						vram += n
					} else {
						gtt += n
					}
				}
			}
			if vram > g.vram.Load() {
				g.vram.Store(vram)
			}
			if gtt > g.gtt.Load() {
				g.gtt.Store(gtt)
			}
			time.Sleep(25 * time.Millisecond)
		}
	}()
	return g
}

func (g *gpuWatch) peak() string {
	return fmt.Sprintf("vram %dMB gtt %dMB", g.vram.Load()/1024, g.gtt.Load()/1024)
}

var punct = regexp.MustCompile(`[^\p{L}\p{N}' ]+`)

// norm and editDistance are asrlab's plain WER; the reported WER comes from
// eval/wer_normalized.py.
func norm(s string) []string {
	s = strings.ToLower(strings.ReplaceAll(s, "-", " "))
	s = punct.ReplaceAllString(s, " ")
	var out []string
	for _, w := range strings.Fields(s) {
		if w = strings.Trim(w, "'"); w != "" {
			out = append(out, w)
		}
	}
	return out
}

func editDistance(a, b []string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}
