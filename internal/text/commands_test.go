package text

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"math/rand"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"gitlab.com/integral-inference/tacita/internal/hextm"
	"gitlab.com/integral-inference/tacita/internal/phonetic"
)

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

		// Beta Repro 2 & Tier 3 paired bare "quote ... quote"
		{"Hi quote, I wonder what this means, quote.", "Hi “I wonder what this means”."},
		{"Hi, quote. This is quote.", "Hi, “This is”."},
		{"He said quote we should ship tomorrow quote.", "He said “we should ship tomorrow”."},
		{"He said quote I am ready end quote.", "He said “I am ready”."},
		{"She said open quote hello quote.", "She said “hello”."},
		{"He asked quote are you ready? Quote.", "He asked “are you ready?”"},
		{"He asked open quote are you ready question mark close quote.", "He asked “are you ready?”"},
		{"He said quote hello. Quote", "He said “hello.”"},
		{"Hi, quote, this is a quote, quote.", "Hi, “this is a quote”."},
		{"He is quote unquote busy.", "He is quote unquote busy."},
		{"Put a literal quote here and quote there.", "Put a quote here and quote there."},

		// Tier 1 extended Apple/Dragon punctuation symbols
		{"Add open bracket 1 close bracket.", "Add [1]."},
		{"Wrap in open brace x close brace.", "Wrap in {x}."},
		{"Wait dot dot dot what happened?", "Wait… what happened?"},
		{"Trail off ellipsis", "Trail off…"},
		{"yes forward slash no", "yes/no"},
		{"http colon forward slash forward slash example", "http://example"},
		{"c colon backslash users", `c:\users`},
		{"well hyphen known", "well-known"},
		{"10 en dash 20", "10–20"},
		{"Wait, em dash, what happened?", "Wait — what happened?"},
		{"Follow at sign tacita", "Follow @tacita"},
		{"Tag hashtag launch", "Tag #launch"},
		{"Item pound sign 5", "Item #5"},
		{"salt ampersand pepper", "salt & pepper"},
		{"Terms apply asterisk", "Terms apply*"},

		// Universal "the word" escape & article guard
		{"Spell the word period carefully.", "Spell the word period carefully."},
		{"Never say the word comma twice.", "Never say the word comma twice."},
		{"Write the word semicolon here.", "Write the word semicolon here."},
		{"Put an asterisk next to it.", "Put an asterisk next to it."},
		{"Add a hashtag at the end.", "Add a hashtag at the end."},
		{"Use an ampersand instead of and.", "Use an ampersand instead of and."},
		{"Put a question mark at the end.", "Put a question mark at the end."},
		{"He is the open quote expert close quote here.", "He is the “expert” here."},
	}
	for _, c := range cases {
		if got := ApplyCommands(c.in); got != c.want {
			t.Errorf("ApplyCommands(%q) =\n  got:  %q\n  want: %q", c.in, got, c.want)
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

func TestPunctuationAwareCustomWordsAndExplicitWords(t *testing.T) {
	// Beta Repro 1: user adds Replacement "quote" -> "\"" (straight quote)
	got := ApplyCustomWords("Hi, quote. This is a test, quote.", map[string]string{"quote": "\""})
	if want := `Hi, "This is a test".`; got != want {
		t.Errorf("straight quote custom replacement = %q; want %q", got, want)
	}
	// User adds Replacement "open q" -> "“" and "close q" -> "”"
	got2 := ApplyCustomWords("Hi, open q. This is a test, close q.", map[string]string{"open q": "“", "close q": "”"})
	if want := "Hi, “This is a test”."; got2 != want {
		t.Errorf("curly quote custom replacement = %q; want %q", got2, want)
	}
	// User adds Replacement "bang" -> "!"
	got3 := ApplyCustomWords("Ship it, bang.", map[string]string{"bang": "!"})
	if want := "Ship it!"; got3 != want {
		t.Errorf("bang custom replacement = %q; want %q", got3, want)
	}
	// User adds Replacement "long dash" -> "—"
	got4 := ApplyCustomWords("Wait, long dash, what?", map[string]string{"long dash": "—"})
	if want := "Wait — what?"; got4 != want {
		t.Errorf("long dash custom replacement = %q; want %q", got4, want)
	}
	// Words tab punctuation entry with SoundsLike alias -> ExplicitWords()
	k := NewKnown(
		map[string]string{"—": "long dash", "Tacita": "tah see tah"},
		map[string]string{"kubernetees": "Kubernetes"},
		phonetic.DefaultOptions(),
	)
	ew := k.ExplicitWords()
	if ew["long dash"] != "—" || ew["kubernetees"] != "Kubernetes" {
		t.Fatalf("ExplicitWords = %+v", ew)
	}
	if _, hasTacita := ew["tah see tah"]; hasTacita {
		t.Errorf("normal phonetic Words entry should stay on phonetic path, not ExplicitWords: %+v", ew)
	}
	got5 := Cleanup("Wait, long dash, deploy kubernetees.", Options{Words: ew, Filler: true, Commands: true})
	if want := "Wait — deploy Kubernetes."; got5 != want {
		t.Errorf("Cleanup with ExplicitWords = %q; want %q", got5, want)
	}
}

func loadOptionalEnBigram(t *testing.T) func(prev, next string) (float64, bool) {
	t.Helper()
	candidates := []string{
		"/home/waffle/foundry/tacita-android/app/src/main/assets/typing/en.hextm",
		"/home/waffle/foundry/tacita-lab/data/parakeet-ultra/langpacks/en/en.hextm",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		r, err := hextm.OpenFile(p, "en")
		if err != nil {
			continue
		}
		t.Cleanup(func() { _ = r.Close() })
		return func(prev, next string) (float64, bool) {
			a, okA := r.IndexOf(prev)
			if !okA {
				return 0, false
			}
			b, okB := r.IndexOf(next)
			if !okB {
				return 0, false
			}
			return r.BigramCost(a, b)
		}
	}
	return nil
}

// TestSpokenPunctuationDisambiguationEval runs a balanced 120-case eval suite
// (60 spoken command utterances + 60 literal prose utterances) enforcing
// >= 95% command recall and <= 1.0% literal false-positive rate (target: 0%).
func TestSpokenPunctuationDisambiguationEval(t *testing.T) {
	bigram := loadOptionalEnBigram(t)

	// 60 spoken-command utterances (must transform cleanly to want)
	commandCases := []struct{ in, want string }{
		{"Hello comma how are you question mark", "Hello, how are you?"},
		{"Hello, comma, how are you? Question mark.", "Hello, how are you?"},
		{"I finished the report period", "I finished the report."},
		{"First sentence period second sentence period", "First sentence. Second sentence."},
		{"We shipped today period new paragraph next sprint starts Monday period", "We shipped today.\n\nNext sprint starts Monday."},
		{"Note colon bring your charger", "Note: bring your charger"},
		{"Subject colon quarterly review", "Subject: quarterly review"},
		{"Items colon apples comma bananas comma pears period", "Items: apples, bananas, pears."},
		{"Step one colon open settings", "Step one: open settings"},
		{"Remember colon never push broken builds", "Remember: never push broken builds"},
		{"Warning colon hot surface", "Warning: hot surface"},
		{"Done exclamation point", "Done!"},
		{"Watch out exclamation mark", "Watch out!"},
		{"Are you coming question mark", "Are you coming?"},
		{"Stop full stop", "Stop."},
		{"First clause semicolon second clause", "First clause; second clause"},
		{"First clause semi colon second clause", "First clause; second clause"},
		{"Line one new line line two", "Line one\nLine two"},
		{"Paragraph one new paragraph paragraph two", "Paragraph one\n\nParagraph two"},
		{"Call me open paren maybe close paren", "Call me (maybe)"},
		{"See open parenthesis section 4 close parenthesis.", "See (section 4)."},
		{"Array open bracket 0 close bracket", "Array [0]"},
		{"Object open brace key close brace", "Object {key}"},
		{"Code open curly brace return 0 close curly brace", "Code {return 0}"},
		{"He said open quote hello close quote", "He said “hello”"},
		{"She said begin quote welcome end quote.", "She said “welcome”."},
		{"He said open quote done unquote.", "He said “done”."},
		{"Hi quote, I wonder what this means, quote.", "Hi “I wonder what this means”."},
		{"Hi, quote. This is quote.", "Hi, “This is”."},
		{"He said quote ship it tomorrow quote.", "He said “ship it tomorrow”."},
		{"The sign says quote keep out quote.", "The sign says “keep out”."},
		{"That is quote genius quote.", "That is “genius”."},
		{"He said quote I am ready end quote.", "He said “I am ready”."},
		{"She said open quote see you soon quote.", "She said “see you soon”."},
		{"He asked quote are you coming? Quote.", "He asked “are you coming?”"},
		{"She yelled quote watch out! Quote.", "She yelled “watch out!”"},
		{"He said quote from now on quote.", "He said “from now on”."},
		{"Hi, quote, this is a quote, quote.", "Hi, “this is a quote”."},
		{"Wait dot dot dot really?", "Wait… really?"},
		{"And so on ellipsis", "And so on…"},
		{"yes forward slash no", "yes/no"},
		{"read forward slash write", "read/write"},
		{"users backslash admin", `users\admin`},
		{"path back slash file", `path\file`},
		{"well hyphen known", "well-known"},
		{"self hyphen driving", "self-driving"},
		{"state hyphen of hyphen the hyphen art", "state-of-the-art"},
		{"pages 10 en dash 20", "pages 10–20"},
		{"Wait em dash let me check", "Wait — let me check"},
		{"I thought about it, dash, maybe tomorrow", "I thought about it - maybe tomorrow"},
		{"Three items, dash, first is speed", "Three items - first is speed"},
		{"Mention at sign waffle", "Mention @waffle"},
		{"Use hashtag tacita", "Use #tacita"},
		{"Order pound sign 42", "Order #42"},
		{"Research ampersand development", "Research & development"},
		{"Conditions apply asterisk", "Conditions apply*"},
		{"period", "."},
		{"comma", ","},
		{"colon", ":"},
		{"I met Ana comma. John said hi", "I met Ana, John said hi"},
	}

	// 60 natural English literal-word utterances (MUST stay 100% unchanged!)
	literalCases := []string{
		"During that period of time everything changed.",
		"There is a thirty day grace period.",
		"The trial period ends tomorrow.",
		"We are in the waiting period right now.",
		"That billing period was unusually high.",
		"She missed her period last month.",
		"I am on my period today.",
		"Period cramps are terrible.",
		"The Jurassic period lasted millions of years.",
		"It is a classic period drama on TV.",
		"We need a brief period of rest.",
		"Over a long period things improve.",
		"That was a short period in history.",
		"The notice period is two weeks.",
		"The probation period lasts ninety days.",
		"What is the vesting period for stock?",
		"We had third period math together.",
		"Look at the 1st period score.",
		"The incubation period is five days.",
		"During the postwar period the economy grew.",
		"His colon surgery went well.",
		"Colon cancer screening saves lives.",
		"The doctor examined his colon carefully.",
		"She had inflammation in her colon.",
		"We drove near Colon in Panama.",
		"The ascending colon looked healthy.",
		"Use the Oxford comma in lists.",
		"Put a comma after the intro.",
		"That is a classic comma splice.",
		"The comma-separated list loaded cleanly.",
		"You missed a comma right there.",
		"Write a hyphen between those two words.",
		"Don't forget the hyphen.",
		"Add a dash of salt to the soup.",
		"We made a mad dash for the gate.",
		"He ran the 100 meter dash in ten seconds.",
		"I ordered Door Dash for dinner.",
		"Check the dash cam footage.",
		"The warning light on the dash turned on.",
		"I have to dash off to a meeting.",
		"Let me dash out for coffee.",
		"Send me a quote for the roof repair.",
		"The quote from the contractor was reasonable.",
		"We got a price quote and another quote from Bob.",
		"My favorite quote is this quote from Twain.",
		"Here is the insurance quote, and here is the repair quote.",
		"Don't quote me on that.",
		"I always quote Shakespeare when I quote poetry.",
		"Can you quote a price and quote a timeline?",
		"To quote him directly, it works.",
		"He is quote unquote busy all week.",
		"Quote of the day: keep shipping.",
		"Just quote him in the email.",
		"Spell the word period carefully.",
		"Never use the word comma twice.",
		"Avoid the word quote in formal specs.",
		"Put an asterisk next to the price.",
		"Add a hashtag to your post.",
		"Use an ampersand instead of the word and.",
		"You forgot a semicolon at the end.",
	}

	if len(commandCases) != 60 || len(literalCases) != 60 {
		t.Fatalf("expected 60+60 cases, got %d+%d", len(commandCases), len(literalCases))
	}

	for _, mode := range []struct {
		name   string
		bigram func(string, string) (float64, bool)
	}{
		{"no-lm", nil},
		{"with-hextm", bigram},
	} {
		if mode.name == "with-hextm" && mode.bigram == nil {
			continue
		}
		cmdOK := 0
		for _, tc := range commandCases {
			got := ApplyCommandsWithOptions(tc.in, "en", mode.bigram)
			if got == tc.want {
				cmdOK++
			} else {
				t.Errorf("[%s] CMD MISS: in=%q\n  got:  %q\n  want: %q", mode.name, tc.in, got, tc.want)
			}
		}
		litFP := 0
		for _, s := range literalCases {
			got := ApplyCommandsWithOptions(s, "en", mode.bigram)
			if got != s {
				litFP++
				t.Errorf("[%s] LITERAL FP: in=%q\n  got: %q", mode.name, s, got)
			}
		}
		recall := 100.0 * float64(cmdOK) / float64(len(commandCases))
		fpRate := 100.0 * float64(litFP) / float64(len(literalCases))
		t.Logf("[%s] WO-4 Eval: Command Recall = %.1f%% (%d/%d), Literal FP = %.2f%% (%d/%d)",
			mode.name, recall, cmdOK, len(commandCases), fpRate, litFP, len(literalCases))
		if recall < 95.0 {
			t.Errorf("[%s] Command Recall %.1f%% < 95.0%%", mode.name, recall)
		}
		if fpRate > 1.0 {
			t.Errorf("[%s] Literal FP %.2f%% > 1.0%%", mode.name, fpRate)
		}
	}
}

// TestEnglishFleursSpokenCommandsFalsePositiveGate runs ApplyCommandsWithOptions
// on every held-out English FLEURS utterance (real natural speech without spoken
// punctuation commands) and verifies < 1.0% false positives.
func TestEnglishFleursSpokenCommandsFalsePositiveGate(t *testing.T) {
	path := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/eval-eu24-test/fleurs-eu-en-UD-v1-GPTQ-d10-w4a16.jsonl.gz"
	f, err := os.Open(path)
	if err != nil {
		t.Skipf("English FLEURS corpus not present locally (%v)", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()

	bigram := loadOptionalEnBigram(t)
	type row struct {
		Hyp string `json:"hyp"`
	}
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	total, changed := 0, 0
	var samples []string
	for sc.Scan() {
		var r row
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			continue
		}
		total++
		in := multiSpace.ReplaceAllString(strings.TrimSpace(r.Hyp), " ")
		got := strings.TrimSpace(ApplyCommandsWithOptions(in, "en", bigram))
		if got != in {
			changed++
			if len(samples) < 10 {
				samples = append(samples, "IN: "+in+" -> OUT: "+got)
			}
		}
	}
	if total == 0 {
		t.Fatal("read 0 English FLEURS rows")
	}
	fpRate := 100.0 * float64(changed) / float64(total)
	t.Logf("English FLEURS held-out natural speech gate (%d utts): FP = %.2f%% (%d/%d)", total, fpRate, changed, total)
	for _, s := range samples {
		t.Log("  FP sample:", s)
	}
	if fpRate > 1.0 {
		t.Errorf("English FLEURS spoken-command FP %.2f%% > 1.0%%", fpRate)
	}
}

// TestSpokenPunctuationSeededFuzz fuzzes ApplyCommandsWithOptions and
// ApplyCustomWords across 2,000 deterministic seeded adversarial utterances.
func TestSpokenPunctuationSeededFuzz(t *testing.T) {
	rng := rand.New(rand.NewSource(20261229))
	tokens := []string{
		"hi", "hello", "the", "a", "an", "my", "grace", "time", "price", "said",
		"quote", "open", "close", "end", "begin", "unquote", "period", "comma",
		"colon", "semicolon", "semi", "hyphen", "dash", "em", "en", "slash",
		"forward", "back", "backslash", "ellipsis", "dot", "question", "mark",
		"exclamation", "point", "new", "line", "paragraph", "paren", "bracket",
		"brace", "curly", "at", "sign", "pound", "hashtag", "ampersand", "asterisk",
		"literal", "word", "of", "cancer", "splice", "test", "café", "naïve",
		"東京", "🚀", "123", "well-known", "quote-unquote",
	}
	gaps := []string{" ", ", ", ". ", "? ", "! ", "; ", ": ", "  ", "-", " - "}

	customMaps := []map[string]string{
		nil,
		{"quote": "\""},
		{"open q": "“", "close q": "”", "bang": "!"},
		{"long dash": "—", "slash": "/"},
	}

	const N = 2000
	t0 := time.Now()
	for iter := 0; iter < N; iter++ {
		nTok := 1 + rng.Intn(18)
		var b strings.Builder
		for k := 0; k < nTok; k++ {
			if k > 0 {
				b.WriteString(gaps[rng.Intn(len(gaps))])
			}
			b.WriteString(tokens[rng.Intn(len(tokens))])
		}
		if rng.Intn(2) == 0 {
			b.WriteString(gaps[rng.Intn(5)])
		}
		in := b.String()
		cm := customMaps[rng.Intn(len(customMaps))]
		out := in
		if cm != nil {
			out = ApplyCustomWords(out, cm)
		}
		out = ApplyCommandsWithOptions(out, "en", nil)
		if !utf8.ValidString(out) {
			t.Fatalf("iter %d produced invalid UTF-8: %q -> %q", iter, in, out)
		}
		if strings.Contains(out, "  ") {
			t.Fatalf("iter %d left double space: %q -> %q", iter, in, out)
		}
		if strings.Contains(out, "“.") || strings.Contains(out, "“,") || strings.Contains(out, ",”.") {
			t.Fatalf("iter %d produced colliding quote punct: %q -> %q", iter, in, out)
		}
	}
	avgUs := float64(time.Since(t0).Microseconds()) / float64(N)
	t.Logf("Seeded WO-4 fuzzer (%d utterances): 0 invariant failures, avg=%.1f us/utt", N, avgUs)
	if avgUs > 500.0 {
		t.Errorf("WO-4 latency regression: %.1f us/utt > 500 us", avgUs)
	}
}
