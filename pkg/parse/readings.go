//ff:func feature=parse type=helper control=selection
//ff:what readings — the candidates one graph of a sign of a pair that stood gives in one way the signs before it stand open, each with the way they stand open after it: a closing of a mark of another shape (the entry is mate's) as deep as that mark at place mate, closing it and what was opened after it; a closing as deep as the nearest sign of its kind at place at; a closing with none of its kind open at loneDepth's depth, the way left as it was; an opening one deeper than what stands open — and, for a quotation mark with one of its kind open, a second opening at that mark's depth, which begins anew in its place (the same mark is not written inside itself: the earlier one was left unclosed)
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func readings(e *entry, sign rune, row pairRow, m rule.Mark, stack []rune, at, mate int, v float64) ([]pairing, []string) {
	kind := string(row.kind)
	switch {
	case e.form == shutName && e.mate:
		return []pairing{{shutName, mate + 1, v}}, []string{string(stack[:mate])}
	case e.form == shutName && at >= 0:
		return []pairing{{shutName, at + 1, v}}, []string{string(stack[:at])}
	case e.form == shutName:
		return []pairing{{shutName, loneDepth(sign, m), v}}, []string{string(stack)}
	case at >= 0 && row.quote != 0:
		return []pairing{{openName, len(stack) + 1, v}, {openName, at + 1, v}}, []string{string(stack) + kind, string(stack[:at]) + kind}
	}
	return []pairing{{openName, len(stack) + 1, v}}, []string{string(stack) + kind}
}
