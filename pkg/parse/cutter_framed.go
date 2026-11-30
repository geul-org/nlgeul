//ff:func feature=parse type=reader control=sequence
//ff:what framed — the facts of a sign the table of pairs reads only at the two ends of a word (barEnds: │): MarkFrameOpen when it is the first letter of its word (the letters between two spaces) and the same sign is the last, with letters between them and no other of the sign among those (│50퍼센트│), MarkFrameShut when it is the last letter of such a word; 0 for any other sign and any other place (a wall with a space beside it, a word of three walls or more: │가│나│, a word with letters before the first wall or after the last)
package parse

import (
	"strings"
	"unicode"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (c *cutter) framed(i int) int {
	if pairRows[c.r[i]].bars&barEnds == 0 {
		return 0
	}
	from, to := i, i+1
	for from > 0 && !unicode.IsSpace(c.r[from-1]) {
		from--
	}
	for to < len(c.r) && !unicode.IsSpace(c.r[to]) {
		to++
	}
	if to-from < 3 || c.r[from] != c.r[i] || c.r[to-1] != c.r[i] || strings.ContainsRune(string(c.r[from+1:to-1]), c.r[i]) {
		return 0
	}
	if i == from {
		return rule.MarkFrameOpen
	}
	return rule.MarkFrameShut
}
