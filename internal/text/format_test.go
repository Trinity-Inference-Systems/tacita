package text

import (
	"strings"
	"testing"
)

func TestFormatNumbers(t *testing.T) {
	cases := []struct{ in, want string }{
		// Cases from the FLEURS number slice (experiments/results/formatting).
		{"Goats seem to have been first domesticated roughly ten thousand years ago.",
			"Goats seem to have been first domesticated roughly 10,000 years ago."},
		{"The site of an infamous naval standoff in eighteen eighty nine when seven ships from Germany",
			"The site of an infamous naval standoff in 1889 when seven ships from Germany"},
		{"Since nineteen sixty six the Sundarbans have been a sanctuary with four hundred tigers and about thirty thousand deer",
			"Since 1966 the Sundarbans have been a sanctuary with 400 tigers and about 30,000 deer"},
		{"Cuomo, fifty three, began his governorship", "Cuomo, 53, began his governorship"},
		{"between one hundred and fifty and two hundred copies", "between 150 and 200 copies"},
		{"lies one hundred and twenty kilometers north", "lies 120 kilometers north"},
		{"lag behind by twenty-five to thirty years", "lag behind by 25 to 30 years"},
		{"the ages sixteen to forty five", "the ages 16 to 45"},
		{"between seven and twenty five or thirty", "between 7 and 25 or 30"},
		{"One hundred and sixty eight times per hour.", "One hundred and sixty eight times per hour."},
		{"Eight hundred and eighty eight.", "Eight hundred and eighty eight."},
		{"from nineteen ninety to twenty ten", "from nineteen ninety to twenty ten"},
		{"in nineteen ninety to two thousand", "in 1990 to 2000"},
		{"since nineteen ninety or twenty twenty", "since 1990 or 2020"},
		// Years after in/since/by/of, including "two thousand and five".
		{"in nineteen oh five", "in 1905"},
		{"by twenty twenty one", "by 2021"},
		{"in two thousand and five", "in 2005"},
		{"of thirteen hundred", "of 1300"},
		{"two thousand people", "2,000 people"},
		{"eight hundred thousand", "800,000"},
		// Single number words, capitalised ones, counts and touching spans stay.
		{"seven ships and ten agents", "seven ships and ten agents"},
		{"The Three Kingdoms epoch", "The Three Kingdoms epoch"},
		{"Twenty Five Dunlap broadsides", "Twenty Five Dunlap broadsides"},
		{"one, two, three related males", "one, two, three related males"},
		{"one two three four", "one two three four"},
		{"nineteen eighty four", "nineteen eighty four"},
		{"in twenty five minutes", "in 25 minutes"},
		{"twenty nine three fourth inches", "twenty nine three fourth inches"},
		{"No numbers here.", "No numbers here."},
		{"", ""},
		{"Café twenty two", "Café 22"},
	}
	for _, c := range cases {
		if got := FormatNumbers(c.in); got != c.want {
			t.Errorf("FormatNumbers(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}

// A 100-word dictation with two numbers.
func BenchmarkFormatNumbers(b *testing.B) {
	s := strings.Repeat("The harbor was the site of an infamous naval standoff when seven ships refused to leave. ", 6) +
		"It happened in eighteen eighty nine and about thirty thousand people watched."
	for b.Loop() {
		FormatNumbers(s)
	}
}
