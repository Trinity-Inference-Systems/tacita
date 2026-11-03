package text

import (
	"fmt"
	"strings"
)

// CheckVocabulary lists custom-word entries that can never take effect, so
// Settings and the log can name them instead of ignoring them silently.
func CheckVocabulary(words map[string]string) []string {
	var problems []string
	first := map[string]string{} // lowercase key -> the entry applied for it
	for _, k := range SortedKeys(words) {
		key := strings.TrimSpace(k)
		switch {
		case key == "":
			problems = append(problems, "an entry with nothing to listen for is never applied")
			continue
		case !strings.ContainsFunc(key, isWordRune):
			problems = append(problems, fmt.Sprintf("%q has no letters or digits, so it never matches", k))
			continue
		case key != k:
			problems = append(problems, fmt.Sprintf("%q starts or ends with a space, so it only matches next to punctuation", k))
		}
		low := strings.ToLower(k)
		if winner, dup := first[low]; dup {
			problems = append(problems, fmt.Sprintf("%q repeats %q (case is ignored), so only %q is used", k, winner, winner))
			continue
		}
		first[low] = k
	}
	return problems
}
