//ff:func feature=parse type=helper control=sequence
//ff:what guessStemName — the name of a stem no table lists (a new word), guessed from its letters and what follows it: the name its candidate is given when it has one (guessAdverbs: 추정:부사), else 추정:용언 before a predicate's tail (predTails) and 추정:체언 before particles, the copula or nothing; the same consonant letter written two or more times (sameConsonants: ㅇㅇㅇ) is a hidden name, 숨김:자음, where no predicate's tail follows; no name for letters that are all signs (sent up as their letters) and for any other run of Hangul consonant letters alone (ㄹ, ㅎㅁ)
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func guessStemName(given, stem string, tail int) Name {
	if given != "" {
		return nameOf(given)
	}
	if tail&predTails == 0 && sameConsonants(stem) {
		return nameOf(hideConsonantName)
	}
	if len(rule.Trim(stem)) == 0 || consonantRun(stem) {
		return Name{}
	}
	if tail&predTails != 0 {
		return nameOf(guessPredName)
	}
	return nameOf(guessNounName)
}
