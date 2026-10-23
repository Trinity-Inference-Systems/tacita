package meeting

import (
	"fmt"
	"strings"
	"testing"

	"gitlab.com/integral-inference/dictatr/internal/speech"
)

func render(lines []SpeechLine) string {
	var out []string
	for _, l := range lines {
		out = append(out, fmt.Sprintf("%d: %s", l.Speaker, l.Text))
	}
	return strings.Join(out, "\n")
}

func TestWordsTakeTheSpeakerHeardWhenTheyWereSaid(t *testing.T) {
	toks := tokens("Shall we start? Yes, let's go. Great, thanks everyone.",
		0.5, 0.8, 1.1, 2.4, 2.7, 3.0, 4.6, 4.9, 5.2)
	rs := []speech.Region{{Start: 0.3, End: 1.5, Speaker: 2}, {Start: 2.2, End: 3.4, Speaker: 0},
		{Start: 4.4, End: 5.6, Speaker: 2}}
	want := "2: Shall we start?\n0: Yes, let's go.\n2: Great, thanks everyone."
	if got := render(Lines(toks, rs)); got != want {
		t.Fatalf("lines:\n%s\nwant:\n%s", got, want)
	}
}

func TestDiarizationJitterInsideASentenceIsSmoothed(t *testing.T) {
	// The region boundary cuts one word of a sentence the other speaker
	// never said; a one-word flip is not a turn.
	toks := tokens("I think we should ship the release on Friday.", 0.5, 0.7, 0.9, 1.1, 1.3, 1.5, 1.7, 1.9, 2.1)
	rs := []speech.Region{{Start: 0.3, End: 1.2, Speaker: 0}, {Start: 1.2, End: 1.4, Speaker: 1},
		{Start: 1.4, End: 2.5, Speaker: 0}}
	if got := render(Lines(toks, rs)); got != "0: I think we should ship the release on Friday." {
		t.Fatalf("lines:\n%s", got)
	}
}

func TestATurnChangeAtAPauseStandsWithoutPunctuation(t *testing.T) {
	toks := tokens("okay sounds good see you then", 0.5, 0.8, 1.0, 2.6, 2.8, 3.0)
	rs := []speech.Region{{Start: 0.3, End: 1.3, Speaker: 0}, {Start: 2.4, End: 3.3, Speaker: 1}}
	if got := render(Lines(toks, rs)); got != "0: okay sounds good\n1: see you then" {
		t.Fatalf("lines:\n%s", got)
	}
}

func TestWordsOutsideEveryRegionJoinTheirNeighbours(t *testing.T) {
	toks := tokens("Right. So the plan is simple.", 0.4, 3.0, 3.2, 3.4, 3.6, 3.8)
	rs := []speech.Region{{Start: 3.0, End: 4.0, Speaker: 1}}
	if got := render(Lines(toks, rs)); got != "1: Right. So the plan is simple." {
		t.Fatalf("lines:\n%s", got)
	}
	if got := render(Lines(toks, nil)); got != "-1: Right. So the plan is simple." {
		t.Fatalf("without diarization:\n%s", got)
	}
}

func TestFragmentSpeakersJoinTheVoiceAroundThem(t *testing.T) {
	// Two people talk for a minute each; clustering split two seconds of
	// the first voice into a third speaker.
	rs := []speech.Region{{Start: 0, End: 30, Speaker: 0}, {Start: 30, End: 32, Speaker: 7},
		{Start: 32, End: 60, Speaker: 0}, {Start: 61, End: 121, Speaker: 1}}
	toks := tokens("The budget is fine. We should ship it. I disagree.", 28.5, 29, 29.5, 30, 30.5, 31.5, 32, 32.5, 62, 62.5)
	if got := render(Lines(toks, rs)); got != "0: The budget is fine. We should ship it.\n1: I disagree." {
		t.Fatalf("lines:\n%s", got)
	}
}
