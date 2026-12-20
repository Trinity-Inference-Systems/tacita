package main

import (
	"math"
	"testing"
)

func TestNormalizeAudioMatchesDesktop(t *testing.T) {
	// -20 dBFS sine wave -> boosted cleanly toward -3 dBFS (0.708).
	n := 1600
	s := make([]float32, n)
	for i := range s {
		s[i] = 0.07 * float32(math.Sin(float64(i)*0.1))
	}
	normalizeAudioInPlace(s)
	var peak float32
	for _, v := range s {
		if a := float32(math.Abs(float64(v))); a > peak {
			peak = a
		}
	}
	if peak < 0.60 || peak > 0.85 {
		t.Fatalf("normalized peak = %v, want ~0.708", peak)
	}
	// Digital silence stays silent.
	zero := make([]float32, 320)
	normalizeAudioInPlace(zero)
	for _, v := range zero {
		if v != 0 {
			t.Fatalf("silence modified to %v", v)
		}
	}
}

func TestFormatterAndSmartInsert(t *testing.T) {
	f := newFormatter(
		`{"kubernetees": "Kubernetes"}`,
		`{"Tacita": "dictator"}`,
		`{"my email": "hello@example.com"}`,
	)
	flags := fmtFiller | fmtNumbers | fmtEmoji | fmtPhonetic | fmtSnippets
	if got := f.format("um, kubernetees has twenty five pods", flags); got != "Kubernetes has 25 pods" {
		t.Fatalf("format got %q", got)
	}
	if got := f.format("my email", flags); got != "hello@example.com" {
		t.Fatalf("snippet got %q", got)
	}
	if got := f.format("Um, Hello World!", flags|fmtSchizo); got != "hello world" {
		t.Fatalf("schizo got %q", got)
	}
	// Mid-sentence insertion adds space and lowercases ordinary words, but keeps "I" and known nouns.
	if got := f.smartInsert("We are going", "To the store.", false); got != " to the store." {
		t.Fatalf("smartInsert mid-sentence got %q", got)
	}
	if got := f.smartInsert("Because", "I said so.", false); got != " I said so." {
		t.Fatalf("smartInsert I got %q", got)
	}
	if got := f.smartInsert("Deploying", "Kubernetes today.", false); got != " Kubernetes today." {
		t.Fatalf("smartInsert known term got %q", got)
	}
	if got := f.smartInsert("Hello.", "How are you?", false); got != " How are you?" {
		t.Fatalf("smartInsert after sentence end got %q", got)
	}
}
