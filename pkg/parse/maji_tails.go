//ff:func feature=parse type=reader control=sequence
//ff:what majiTails — the tail of the closing 지 that ends at j right after 마 when 아니하, 않 or 못하 is written right after it (majiNexts): 마 is then the stem 말 with its ㄹ dropped (마지아니하였다 = 말+지 아니하+였+다; clause 18 of the orthography, the note), read with a word table after a predicate's stem of the table, the closing judged by the stem's own last syllable 말
package parse

import (
	"slices"
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// The words 마지않 and 마지못하 of a word table stand as they are; this
// reading stands next to them and reads the same letters where the
// table has no such word (마지아니하).
func (sc *scan) majiTails(j int) []tail {
	rest := string(sc.s[j:])
	if !sc.ix.lexed || j < 2 || sc.s[j-2] != '마' || sc.s[j-1] != '지' || !slices.ContainsFunc(majiNexts, func(w string) bool { return strings.HasPrefix(rest, w) }) {
		return nil
	}
	e := sc.ix.ji
	v := sc.judge(e, j-1, j, rule.Piece{Form: "지", HasStem: true, Prev: '말', Next: -1})
	if v <= 0 {
		return nil
	}
	return []tail{{start: j - 1, pieces: []piece{sc.entryPiece(e, "지", v)}, base: '말', noYo: e.noYo, close: e, head: e.head, gate: sc.ix.pred}}
}
