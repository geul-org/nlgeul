//ff:func feature=parse type=reader control=sequence
//ff:what TestGuessAdverbs — a stem no table lists with nothing after it whose letters are a run of syllables written twice has one candidate named 추정:부사 with no verdict of its own; a stem with markers after it and a stem of any other letters have none
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestGuessAdverbs(t *testing.T) {
	got := guessAdverbs("뚜루뚜루", tail{start: 4})
	if len(got) != 1 || got[0].name != "추정:부사" || got[0].v != 0 || got[0].kind != 0 || got[0].stem != "뚜루뚜루" || got[0].wrote != "" {
		t.Fatal(got)
	}
	if got := guessAdverbs("뚜루뚜루", tail{start: 4, pieces: []piece{{"는", "보조사:는", 1, -1, rule.TailAux, false, ""}}}); got != nil {
		t.Fatal("with a marker after it", got)
	}
	if got := guessAdverbs("뚜루뚜", tail{start: 3}); got != nil {
		t.Fatal("letters not written twice", got)
	}
}
