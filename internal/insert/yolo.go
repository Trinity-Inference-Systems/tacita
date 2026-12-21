package insert

import "strings"

// MatchesApp reports whether focus's app identifier (the prefix before "|")
// matches any entry in allowlist by case-insensitive substring. An empty focus
// or empty allowlist never matches.
func MatchesApp(focus string, allowlist []string) bool {
	if focus == "" || len(allowlist) == 0 {
		return false
	}
	app, _, _ := strings.Cut(focus, "|")
	app = strings.ToLower(strings.TrimSpace(app))
	if app == "" {
		return false
	}
	for _, entry := range allowlist {
		e := strings.ToLower(strings.TrimSpace(entry))
		if e != "" && strings.Contains(app, e) {
			return true
		}
	}
	return false
}
