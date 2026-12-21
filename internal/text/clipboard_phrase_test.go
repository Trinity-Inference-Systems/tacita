package text

import (
	"strings"
	"testing"
)

func TestSpliceClipboardVerbatim(t *testing.T) {
	calls := 0
	read := func() string {
		calls++
		return "https://gitlab.com/integral-inference/tacita?ref=MAIN_123"
	}

	// Normal dictation: never touches clipboard.
	out, ok := SpliceClipboard("hello world", read)
	if ok || out != "hello world" || calls != 0 {
		t.Fatalf("unexpected splice on normal text: out=%q ok=%v calls=%d", out, ok, calls)
	}

	// Inline trigger preserves surrounding punctuation and exact verbatim clipboard casing/symbols.
	out, ok = SpliceClipboard("Check out my clipboard.", read)
	want := "Check out https://gitlab.com/integral-inference/tacita?ref=MAIN_123."
	if !ok || out != want || calls != 1 {
		t.Fatalf("got %q (ok=%v calls=%d), want %q", out, ok, calls, want)
	}

	// "paste my clipboard" consumes "paste" too.
	out, ok = SpliceClipboard("Here it is: Paste my clipboard", read)
	want = "Here it is: https://gitlab.com/integral-inference/tacita?ref=MAIN_123"
	if !ok || out != want {
		t.Fatalf("got %q (ok=%v), want %q", out, ok, want)
	}

	// Empty clipboard leaves phrase untouched.
	out, ok = SpliceClipboard("Send my clipboard", func() string { return "   " })
	if ok || out != "Send my clipboard" {
		t.Fatalf("empty clipboard should not modify text: got %q ok=%v", out, ok)
	}

	// Oversized clipboard (>32 KiB) safely ignored.
	huge := strings.Repeat("a", maxClipboardSpliceBytes+1)
	out, ok = SpliceClipboard("Send my clipboard", func() string { return huge })
	if ok || out != "Send my clipboard" {
		t.Fatalf("oversized clipboard should not splice: ok=%v", ok)
	}
}
