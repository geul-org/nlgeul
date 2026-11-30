//ff:func feature=parse type=reader control=sequence
//ff:what headSlash — the slash a unit begins with, read as a path's head with Hangul right after it (the path is the slash alone: /좌측, /에), is also read as a word of its own, as a sign between letters is (sc.mid at the unit's first place): the candidates its graphs let stand for a sign right before the letters that are read (/[:기호:빗금] 좌측); the reading of the path stays beside it (/[열:경로]+에)
package parse

import (
	"slices"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// The letters do not tell whether a slash right before Hangul is the
// root of a path with markers written onto it (/에) or the sign 빗금
// before a word (/좌측): both are read.
func (sc *scan) headSlash() {
	a, ok := sc.atoms[0]
	if !ok || a.end != 1 || len(sc.s) < 2 || sc.s[0] != '/' || !slices.Equal(a.names, []string{pathName}) {
		return
	}
	m := sc.midFacts(0, 1)
	m.Facts |= rule.MarkLeads
	sc.mid[0] = midSign{candidates: slashParts(sc.judgeMark(sc.ix.marks['/'], m, "/"))}
}
