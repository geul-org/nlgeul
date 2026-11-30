//ff:func feature=parse type=helper control=sequence
//ff:what TestNearOfGuess — a candidate whose stem is named by a guess is read by the rules of a sentence as one whose stem has no name is: its letters with no name; guessed a nominal it ends in a nominal and may stand after an adnominal, guessed an adverb it does neither
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestNearOfGuess(t *testing.T) {
	word := func(parts ...Part) Branch { return Branch{Words: []Eojeol{{Parts: parts}}} }
	bare := nearOf(word(Part{Text: "뚜루", Stem: true}))
	if got := nearOf(word(Part{Text: "뚜루", Stem: true, Name: Name{"추정", "체언"}})); got != bare || got != (rule.Near{Stem: "뚜루", Nominal: true, Modifiable: true}) {
		t.Fatal(got)
	}
	end := Part{Text: "다", Name: Name{Kind: "맺음", Form: "다"}}
	if got := nearOf(word(Part{Text: "뚜루하", Stem: true, Name: Name{"추정", "용언"}}, end)); got != nearOf(word(Part{Text: "뚜루하", Stem: true}, end)) || got.Kind != "" || !got.Pred {
		t.Fatal(got)
	}
	if got := nearOf(word(Part{Text: "뚜루뚜루", Stem: true, Name: Name{"추정", "부사"}})); got != (rule.Near{Stem: "뚜루뚜루"}) {
		t.Fatal(got)
	}
}
