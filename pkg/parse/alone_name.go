//ff:func feature=parse type=reader control=sequence
//ff:what aloneName — the name of one run of a name bound by hyphens as it is read standing alone: a run of digits as the number it is (sideNumberName: 19[:수:십진]), a word of the word table as the first kind that stands for it (LENGTH[ko:열쇠:체언]), any other run as a run of Latin letters and digits no table lists (Zxq[:열:영숫자])
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (ix *index) aloneName(run string) Name {
	if strings.IndexFunc(run, func(r rune) bool { return r < '0' || r > '9' }) < 0 {
		return sideNumberName(run)
	}
	if known := ix.knownCandidates(run, rule.TailBare, true, false, false, false, false, false); len(known) > 0 && known[0].v > 0 {
		return partName(known[0].name, run)
	}
	return nameOf(runName)
}
