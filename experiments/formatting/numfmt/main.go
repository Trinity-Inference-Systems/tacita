// Command numfmt checks that text.FormatNumbers matches the measured Python
// rule set (experiments/formatting/itn.py, variant r2): it applies
// FormatNumbers to every hypothesis of BASE and compares with the same line
// of R2, both asrlab-style JSON lines (optionally gzipped).
//
//	go run ./experiments/formatting/numfmt BASE.jsonl.gz R2.jsonl.gz
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"gitlab.com/integral-inference/dictatr/internal/text"
)

type row struct {
	Wav string `json:"wav"`
	Hyp string `json:"hyp"`
}

func load(path string) ([]row, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		z, err := gzip.NewReader(f)
		if err != nil {
			return nil, err
		}
		r = z
	}
	var rows []row
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var x row
		if err := json.Unmarshal(sc.Bytes(), &x); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		rows = append(rows, x)
	}
	return rows, sc.Err()
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: numfmt BASE.jsonl[.gz] R2.jsonl[.gz]")
		os.Exit(2)
	}
	base, err := load(os.Args[1])
	if err != nil {
		fail(err)
	}
	want, err := load(os.Args[2])
	if err != nil {
		fail(err)
	}
	if len(want) != len(base) {
		fail(fmt.Errorf("%d lines against %d", len(base), len(want)))
	}
	changed, differ := 0, 0
	for i, b := range base {
		got := text.FormatNumbers(b.Hyp)
		if got != b.Hyp {
			changed++
		}
		if got != want[i].Hyp || b.Wav != want[i].Wav {
			differ++
			fmt.Printf("%s\n  go:     %s\n  python: %s\n", b.Wav, got, want[i].Hyp)
		}
	}
	fmt.Printf("%s: %d hypotheses, %d rewritten, %d differ from the Python rules\n",
		os.Args[1], len(base), changed, differ)
	if differ > 0 {
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
