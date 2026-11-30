//ff:func feature=parse type=reader control=sequence
//ff:what TestStepOfGuess — a stem that does not stand (a new word) is named by a guess: 추정:체언 before a particle and with nothing after it, 추정:용언 before a predicate's tail, the name its candidate is given (추정:부사) when it has one, each with the new word's verdict; a run of consonant letters alone has no name
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestStepOfGuess(t *testing.T) {
	sc := scanOf("뚜루뚜루는")
	free := stemCandidate{kindCandidate{}, "뚜루뚜루", ""}
	to := tail{start: 4, pieces: []piece{{"는", "보조사:는", 1, -1, rule.TailAux, false, ""}}}
	if e := sc.stepOf(0, 5, to, free); e.sig != "뚜루뚜루[추정:체언]+는[보조사:는]" || e.verdict != sc.unlisted(0, 5, "뚜루뚜루", to) {
		t.Fatal("before a particle", e)
	}
	pred := tail{start: 4, pieces: []piece{{"는", "꾸밈:는", 1, -1, rule.TailVerb, false, ""}}}
	if e := sc.stepOf(0, 5, pred, free); e.sig != "뚜루뚜루[추정:용언]+는[꾸밈:는]" {
		t.Fatal("before a predicate's tail", e)
	}
	alone := tail{start: 4}
	noun := sc.stepOf(0, 4, alone, free)
	adverb := sc.stepOf(0, 4, alone, stemCandidate{kindCandidate{name: guessAdvName}, "뚜루뚜루", ""})
	if noun.sig != "뚜루뚜루[추정:체언]" || adverb.sig != "뚜루뚜루[추정:부사]" || adverb.verdict != noun.verdict || adverb.pref != noun.pref || adverb.kind != 0 {
		t.Fatal("with nothing after it", noun, adverb)
	}
	if e := scanOf("ㅂㅂㅂ").stepOf(0, 3, tail{start: 3}, stemCandidate{kindCandidate{}, "ㅂㅂㅂ", ""}); e.sig != "ㅂㅂㅂ" || e.word.Parts[0].Name != (Name{}) {
		t.Fatal("a run of consonant letters alone", e)
	}
}
