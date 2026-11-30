//ff:func feature=parse type=reader control=sequence
//ff:what stopFacts — the facts of the dots from start to end: what stands on each side (nothing at the unit's edges), how many dots there are, and whether a number ends right before them with a Latin letter right after (MarkNumLetter: 7.Summary)
package parse

import (
	"unicode"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// A number ends at start only where no joining candidate stood for the
// dot (closeAtom): 3.5, a.com and 1.txt are atoms across it.
func (sc *scan) stopFacts(start, end int) rule.Mark {
	m := rule.Mark{Run: end - start}
	if start > 0 {
		m.Left = sideOf(string(sc.s[start-1]))
	}
	if end < len(sc.s) {
		m.Right = sideOf(string(sc.s[end]))
	}
	if sc.numEnds[start] && end < len(sc.s) && unicode.IsLetter(sc.s[end]) && unicode.Is(unicode.Latin, sc.s[end]) {
		m.Facts |= rule.MarkNumLetter
	}
	return m
}
