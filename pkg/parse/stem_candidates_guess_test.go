//ff:func feature=parse type=reader control=sequence
//ff:what TestStemCandidatesGuess — a stem no table lists whose letters are a run of syllables written twice, with nothing after it, is a new word and right after it a candidate guessed an adverb; with a marker after it, and for any other letters, the new word alone
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestStemCandidatesGuess(t *testing.T) {
	got := scanOf("뚜루뚜루 간다").stemCandidates(0, tail{start: 4}, false, false)
	if len(got) != 2 || got[0] != (stemCandidate{kindCandidate{}, "뚜루뚜루", ""}) || got[1] != (stemCandidate{kindCandidate{name: guessAdvName}, "뚜루뚜루", ""}) {
		t.Fatal(got)
	}
	marked := tail{start: 4, pieces: []piece{{"는", "보조사:는", 1, -1, rule.TailAux, false, ""}}}
	if got := scanOf("뚜루뚜루는").stemCandidates(0, marked, false, false); len(got) != 1 || got[0].name != "" {
		t.Fatal("with a marker after it", got)
	}
	if got := scanOf("뚜루뚜 간다").stemCandidates(0, tail{start: 3}, false, false); len(got) != 1 || got[0].name != "" {
		t.Fatal("letters not written twice", got)
	}
}
