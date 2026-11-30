//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what tildeAt — the range sign that ends at j after a number and its unit (with any suffixes written onto the unit: rangeLefts) and before another number (1월~3월, 460년경~370년): the tails it closes, as the full stop closes a word, one for each candidate of the sign that stands; the sign cut off alone is no number, so its piece is named as the sign table names the sign (~[:기호:물결표]), not as two numbers a range sign joins are (3~5[:수:범위])
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (sc *scan) tildeAt(j int) []tail {
	if !strings.ContainsRune(tildeSigns, sc.at(j-1)) {
		return nil
	}
	lefts := sc.rangeLefts(j - 1)
	if len(lefts) == 0 {
		return nil
	}
	var out []tail
	for _, r := range shownNames(sc.judgeMark([]*entry{sc.ix.tilde}, rule.Mark{Left: rule.SideHangul, Right: sideOf(string(sc.at(j))), Run: 1}, string(sc.at(j-1)))) {
		out = append(out, joined(lefts, piece{text: string(sc.at(j - 1)), names: signNames[sc.at(j-1)][0], verdict: r.v})...)
	}
	return out
}
