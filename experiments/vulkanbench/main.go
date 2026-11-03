// Command vulkanbench decodes a manifest's clips whole, pass after pass,
// through dictatr's Vulkan recognizer (internal/speech.Vulkan) and reports
// how the process's memory develops under a session policy: anonymous and
// file RSS from /proc/self/status and the amdgpu GTT and VRAM of the
// process from its DRM fdinfo. It needs a binary built with -tags vulkan
// (see experiments/results/vulkan/README.md); other builds exit with the
// recognizer's "built without Vulkan support" error.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/speech"
)

type item struct {
	Wav       string `json:"wav"`
	Reference string `json:"reference"`
	Norm      string `json:"norm"`
}

// record is one decode of the first pass, for eval/wer_normalized.py.
type record struct {
	Wav     string  `json:"wav"`
	Ref     string  `json:"ref"`
	Hyp     string  `json:"hyp"`
	Seconds float64 `json:"seconds"`
	Latency float64 `json:"latency"`
}

// status returns /proc/self/status fields in MB.
func status(keys ...string) []int {
	f, err := os.Open("/proc/self/status")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	v := map[string]int{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, val, ok := strings.Cut(sc.Text(), ":")
		if ok {
			n, _ := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(val), "kB")))
			v[k] = n / 1024
		}
	}
	out := make([]int, len(keys))
	for i, k := range keys {
		out[i] = v[k]
	}
	return out
}

var (
	fdinfoKB = regexp.MustCompile(`(?m)^drm-memory-(vram|gtt):\s+(\d+) KiB`)
	clientID = regexp.MustCompile(`drm-client-id:\s+(\d+)`)
)

// gpu returns the process's current amdgpu VRAM and GTT in MB.
func gpu() (vram, gtt int64) {
	files, _ := filepath.Glob("/proc/self/fdinfo/*")
	seen := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "drm-driver:\tamdgpu") {
			continue
		}
		id := clientID.FindString(string(b))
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
	return vram / 1024, gtt / 1024
}

func cpuTime() float64 {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		panic(err)
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano()).Seconds()
}

func quantiles(v []float64) string {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return fmt.Sprintf("p50=%.3fs p90=%.3fs max=%.3fs", s[len(s)/2], s[len(s)*9/10], s[len(s)-1])
}

func loadavg() string {
	b, _ := os.ReadFile("/proc/loadavg")
	f := strings.Fields(string(b))
	if len(f) < 3 {
		return "?"
	}
	return strings.Join(f[:3], " ")
}

func main() {
	model := flag.String("model", "data/gpu/models/unified-en/parakeet-unified-en-0.6b-Q8_0.gguf", "GGUF file")
	threads := flag.Int("threads", 4, "CPU threads (dictatr's default asr.threads)")
	passes := flag.Int("passes", 3, "passes over the manifest")
	rotate := flag.Int("rotate", 0, "replace the session after this many decodes (0 = never)")
	trim := flag.Bool("trim", false, "return freed heap pages to the system after every decode (timed apart from the decode)")
	trimIdle := flag.Duration("trim-idle", 0, "the recognizer's TrimIdle (0 = off)")
	every := flag.Int("every", 50, "report memory after this many decodes")
	pause := flag.Duration("pause", 0, "idle this long before each report, as between dictations")
	hyp := flag.String("hyp", "", "write the first pass's transcripts here (JSON lines)")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: vulkanbench [flags] manifest.json")
		os.Exit(2)
	}
	data, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		panic(err)
	}
	var items []item
	if err := json.Unmarshal(data, &items); err != nil {
		panic(err)
	}

	fmt.Printf("# load %s\n", loadavg())
	fmt.Printf("# model=%s threads=%d passes=%d rotate=%d trim=%v trim-idle=%v pause=%v items=%d\n", *model, *threads,
		*passes, *rotate, *trim, *trimIdle, *pause, len(items))
	v, err := speech.NewVulkan(speech.VulkanConfig{Model: *model, Threads: *threads, RotateEvery: *rotate, TrimIdle: *trimIdle})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer v.Close()
	t0 := time.Now()
	if err := v.Warm(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// Go's own heap is returned to the system before each sample, so the
	// anonymous RSS left is the library's (go= is what the Go runtime holds).
	report := func(n int) {
		debug.FreeOSMemory()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		m := status("VmRSS", "RssAnon", "RssFile", "VmHWM")
		vram, gtt := gpu()
		fmt.Printf("decodes=%d rss=%dMB anon=%dMB go=%dMB file=%dMB hwm=%dMB gtt=%dMB vram=%dMB\n", n, m[0], m[1],
			(ms.HeapInuse+ms.StackInuse)>>20, m[2], m[3], gtt, vram)
	}
	fmt.Printf("warm (load + probe decode) %.2fs on %s\n", time.Since(t0).Seconds(), v.Backend())
	report(0)

	var out *json.Encoder
	if *hyp != "" {
		f, err := os.Create(*hyp)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		out = json.NewEncoder(f)
	}
	n := 0
	resumed := false
	for p := range *passes {
		lat := make([]float64, 0, len(items))
		var trims, firsts []float64
		var cpu, audioSec float64
		wall0 := time.Now()
		for _, it := range items {
			clip, _, err := audio.ReadWAV(it.Wav)
			if err != nil {
				panic(err)
			}
			audioSec += float64(len(clip)) / audio.SampleRate
			cpu0, start := cpuTime(), time.Now()
			toks, err := v.Recognize(clip)
			if err != nil {
				panic(err)
			}
			lat = append(lat, time.Since(start).Seconds())
			cpu += cpuTime() - cpu0
			if resumed {
				firsts = append(firsts, lat[len(lat)-1])
				resumed = false
			}
			if *trim {
				t0 := time.Now()
				v.Trim()
				trims = append(trims, time.Since(t0).Seconds())
			}
			n++
			if p == 0 && out != nil {
				var b strings.Builder
				for _, t := range toks {
					b.WriteString(t.Text)
				}
				ref := it.Reference
				if ref == "" {
					ref = it.Norm
				}
				_ = out.Encode(record{Wav: it.Wav, Ref: ref, Hyp: strings.TrimSpace(b.String()),
					Seconds: float64(len(clip)) / audio.SampleRate, Latency: lat[len(lat)-1]})
			}
			if n%*every == 0 {
				if *pause > 0 {
					time.Sleep(*pause)
					resumed = true
				}
				report(n)
			}
		}
		fmt.Printf("pass %d: latency %s, %.3f CPU-s per audio-s, wall %.0fs, load %s\n", p+1, quantiles(lat),
			cpu/audioSec, time.Since(wall0).Seconds(), loadavg())
		if len(firsts) > 0 {
			fmt.Printf("pass %d: first decode after a pause %s\n", p+1, quantiles(firsts))
		}
		if *trim {
			fmt.Printf("pass %d: trim %s\n", p+1, quantiles(trims))
		}
	}
	report(n)
}
