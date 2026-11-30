//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestLatinHeadCandidates — a run of Latin letters (and digits) with Hangul syllables after it that end in a nominal of the table is read whole as a new nominal with a new word's verdict where no predicate's tail follows; no Latin letter in the run, no Hangul after it, a letter that is no Hangul syllable after it, no nominal at its end, a title or a dependent noun right after the run (K교수), and a predicate's tail after it give none
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestLatinHeadCandidates(t *testing.T) {
	ix := wordsScan("x", layerCost).ix
	got := ix.latinHeadCandidates("SK가나학교", rule.TailCase)
	if len(got) != 1 || got[0].name != guessNounName || got[0].v != ix.unknown || got[0].kind != 0 {
		t.Fatal(got)
	}
	if got := ix.latinHeadCandidates("A1학교", rule.TailBare); len(got) != 1 {
		t.Fatal("a run of letters and digits", got)
	}
	for _, stem := range []string{"12학교", "SK", "SK학교a", "SK가나다", "SK물", "K교수", "A씨학교"} {
		if got := ix.latinHeadCandidates(stem, rule.TailBare); got != nil {
			t.Fatal(stem, got)
		}
	}
	if got := ix.latinHeadCandidates("SK학교", rule.TailPred); got != nil {
		t.Fatal("a predicate's tail", got)
	}
}
