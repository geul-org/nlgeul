//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what latinHeadCandidates — the candidate of a stem that is a name written with a run of Latin letters (and digits) at its head and Hangul syllables after it that end in a nominal of the word table of two syllables or more (hangulNominalEnd: SK생명보험, AP통신, B병원), read whole as a new nominal (추정:체언) where no predicate's tail follows, with a new word's verdict (unknown); none for another stem (B형: one syllable after the run, a suffix or a unit; Spec말고: no nominal at the end; K교수, C양의, A씨: a title or a dependent noun the spelling rules write apart begins the Hangul: apartHead)
package parse

import (
	"unicode"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// A new word's graph turns such letters down for the change of script
// inside them (whyChange: A씨, K팝 are a run and a word of the tables),
// but the name of a company or a body is one proper noun (the user's
// decision of 2026-11-30), so the whole stem stands once more beside
// its other readings, valued as a new word is. Such a name ends in what
// it is a name of (생명보험, 통신, 병원): one syllable after a run is a
// suffix or a unit (B형, K군, n값), letters that end in no nominal are
// no name (Qd없는게, Spec말고), and a title or a dependent noun right
// after the run is written apart from it, not part of a name (K교수,
// C양: crossesChange turns down the whole new word there).
func (ix *index) latinHeadCandidates(stem string, tail int) []kindCandidate {
	r := []rune(stem)
	k, latin := 0, false
	for k < len(r) && rule.RunRune(r[k]) {
		latin = latin || unicode.Is(unicode.Latin, r[k])
		k++
	}
	if !latin || k == len(r) || tail&predTails != 0 {
		return nil
	}
	for _, c := range r[k:] {
		if c < '가' || c > '힣' {
			return nil
		}
	}
	if !ix.hangulNominalEnd(string(r[k:])) || apartHead(string(r[k:])) {
		return nil
	}
	return []kindCandidate{{0, guessNounName, ix.unknown}}
}
