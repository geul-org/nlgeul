//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestGuessStemName — the guessed name of a stem no table lists: the name its candidate is given when it has one, 추정:용언 before a predicate's tail, 추정:체언 before particles, the copula or nothing; 숨김:자음 for one consonant letter written two or more times where no predicate's tail follows; no name for letters that are all signs and for any other run of Hangul consonant letters alone
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestGuessStemName(t *testing.T) {
	if got := guessStemName("추정:부사", "뚜루뚜루", rule.TailBare); got != (Name{"추정", "부사"}) {
		t.Fatal("the name the candidate is given", got)
	}
	for _, tail := range []int{rule.TailPred, rule.TailVerb, rule.TailAdj, rule.TailExist} {
		if got := guessStemName("", "뚜루하", tail); got != (Name{"추정", "용언"}) {
			t.Fatal("before a predicate's tail", tail, got)
		}
	}
	for _, tail := range []int{rule.TailBare, rule.TailCase, rule.TailAux, rule.TailPolite, rule.TailCopula} {
		if got := guessStemName("", "뚜루", tail); got != (Name{"추정", "체언"}) {
			t.Fatal("before particles, the copula or nothing", tail, got)
		}
	}
	if got := guessStemName("", "->", rule.TailBare); got != (Name{}) {
		t.Fatal("letters that are all signs", got)
	}
	if got := guessStemName("", "ㅂㅂㅂ", rule.TailCase); got != (Name{"숨김", "자음"}) {
		t.Fatal("one consonant letter written again and again", got)
	}
	if got := guessStemName("", "ㅂㅂㅂ", rule.TailPred); got != (Name{}) {
		t.Fatal("the same before a predicate's tail", got)
	}
	if got := guessStemName("", "ㅂㅈ", rule.TailCase); got != (Name{}) {
		t.Fatal("a run of different consonant letters", got)
	}
	if got := guessStemName("", "ㅂ", rule.TailBare); got != (Name{}) {
		t.Fatal("one consonant letter alone", got)
	}
	if got := guessStemName("", "ㅂ뚜", rule.TailCase); got != (Name{"추정", "체언"}) {
		t.Fatal("a consonant letter with a syllable", got)
	}
}
