//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestGuessHidden — one consonant letter with 씨 written onto it has one candidate named 숨김:자음 with no verdict of its own before particles, the copula or nothing; none before a predicate's tail, and none for any other stem
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestGuessHidden(t *testing.T) {
	for _, tail := range []int{rule.TailBare, rule.TailCase, rule.TailAux, rule.TailCopula} {
		got := guessHidden("ㅂ씨", tail)
		if len(got) != 1 || got[0] != (stemCandidate{kindCandidate{name: "숨김:자음"}, "ㅂ씨", ""}) {
			t.Fatal(tail, got)
		}
	}
	if got := guessHidden("ㅂ씨", rule.TailPred); got != nil {
		t.Fatal("before a predicate's tail", got)
	}
	if got := guessHidden("뚜씨", rule.TailBare); got != nil {
		t.Fatal("a syllable before 씨", got)
	}
}
