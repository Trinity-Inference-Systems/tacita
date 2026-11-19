package text

import "testing"

func TestPlainIsLowercaseWithoutPunctuationOrLayout(t *testing.T) {
	for in, want := range map[string]string{
		"Okay, so I don't think that's right.":         "okay so i dont think thats right",
		"Wait—what?! It's a well-known Kubernetes bug": "wait what its a well known kubernetes bug",
		"First line.\nSecond line.\n\nNew paragraph.":  "first line second line new paragraph",
		"We shipped 25 builds in 2024 😊":               "we shipped 25 builds in 2024",
		"  ...  ":                                      "",
	} {
		if got := Plain(in); got != want {
			t.Errorf("Plain(%q) = %q, want %q", in, got, want)
		}
	}
}
