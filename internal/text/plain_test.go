package text

import "testing"

func TestPlainIsLowercaseWithoutPunctuationOrLayout(t *testing.T) {
	for in, want := range map[string]string{
		"Okay, so I don't think that's right.":         "okay so i dont think thats right",
		"Wait—what?! It's a well-known Kubernetes bug": "wait what its a well known kubernetes bug",
		"First line.\nSecond line.\n\nNew paragraph.":  "first line second line new paragraph",
		"We shipped 25 builds in 2024 😊":               "we shipped 25 builds in 2024",
		"  ...  ":                                      "",
		"It costs $99 to ship on the App Store.":       "it costs 99 dollars to ship on the app store",
		"That's only $1!":                              "thats only 1 dollar",
		"About $12.50 or $1,200 total.":                "about 12.50 dollars or 1200 dollars total",
		"They raised $5 million yesterday.":            "they raised 5 million dollars yesterday",
		"It's 80% faster and 99.5% accurate.":          "its 80 percent faster and 99.5 percent accurate",
		"Tickets are €50 or £20.":                      "tickets are 50 euros or 20 pounds",
		"It's 72° outside, mac & cheese, 2 + 2 = 4.":   "its 72 degrees outside mac and cheese 2 plus 2 equals 4",
		"We are #1 right now.":                         "we are number 1 right now",
	} {
		if got := Plain(in); got != want {
			t.Errorf("Plain(%q) = %q, want %q", in, got, want)
		}
	}
}
