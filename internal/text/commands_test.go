package text

import "testing"

func TestApplyCommands(t *testing.T) {
	cases := []struct{ in, want string }{
		// The recognizer's punctuation around a command yields to it.
		{"Hello, comma, how are you? Question mark.", "Hello, how are you?"},
		// A sentence the recognizer ended at a mid-sentence command is
		// rejoined; a name after it keeps its capital.
		{"Hello comma. How are you question mark", "Hello, how are you?"},
		{"I met Ana comma. John said hi", "I met Ana, John said hi"},
		{"is it done question mark yes it is exclamation point", "is it done? Yes it is!"},
		{"First line new line second line period", "First line\nSecond line."},
		// Punctuation before a layout command is the recognizer's sentence end.
		{"Thanks for the notes. New paragraph. Next topic is the budget.",
			"Thanks for the notes.\n\nNext topic is the budget."},
		{"He said open quote hello close quote and left.", "He said “hello” and left."},
		{"Call me open paren maybe close paren.", "Call me (maybe)."},
		{"first semi-colon second", "first; second"},
		{"Put a literal comma here.", "Put a comma here."},
		{"Write literal new line on the board.", "Write new line on the board."},
		{"The comma-separated list.", "The comma-separated list."},
		{"Nothing to see here.", "Nothing to see here."},
	}
	for _, c := range cases {
		if got := ApplyCommands(c.in); got != c.want {
			t.Errorf("ApplyCommands(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}

func TestCleanupJoinsNumbersAcrossFillersBeforeCommands(t *testing.T) {
	o := Options{Filler: true, Numbers: true, Commands: true}
	got := Cleanup("we need twenty um five servers comma new line thanks", o)
	if want := "we need 25 servers,\nThanks"; got != want {
		t.Errorf("got %q; want %q", got, want)
	}
}
