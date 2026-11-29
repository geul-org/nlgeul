//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what judge — run the graphs of a sign of a pair for one way the signs before it may stand open: the candidates that stand, each with its depth (an opening sign one deeper than what stands open, a closing sign as deep as the nearest sign of its kind that stands open, a sign that closes with none of its kind open loneDepth's, a quotation mark that closes a mark of another shape as deep as that mark, an opening quotation mark with one of its kind open also at that one's depth: readings), its graph's verdict and the way the signs stand open after it (that of a sign that closes with none of its kind open is the way as it was), and the trace lines when a trace is kept
package parse

import (
	"fmt"
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// A closing sign closes the nearest sign of its kind and with it what
// was opened after that and not closed. A closing sign with none of its
// kind open in the way (only loneShutGraph and loneBracketGraph let one
// stand) closes nothing: what stands open is left as it is, and its
// depth is loneDepth's (0 for a quotation mark, as the place of the
// nearest sign of its kind plus one with none found, and for a round
// bracket right after a digit, which numbers an item; 1 for a bracket,
// whose opening sign stood before the sentence, and for a quotation mark
// right after a mark that ends a sentence, whose quotation began in a
// sentence before). A quotation mark with none of its kind open and a
// mark of another shape of its own open (mateAt: “ before ") closes that
// one (mateShutGraph), and an opening quotation mark with one of its kind
// open is read twice, inside it and in its place (readings).
func (c *cutter) judge(i int, row pairRow, m rule.Mark, way string) ([]pairing, []string, []string) {
	var candidates []pairing
	var after, notes []string
	stack := []rune(way)
	at := strings.LastIndex(way, string(row.kind))
	mate := -1
	if at >= 0 {
		m.Facts |= rule.MarkOpened
		at = len([]rune(way[:at]))
	} else if mate = mateAt(stack, row); mate >= 0 {
		m.Facts |= rule.MarkMateOpened
	}
	for _, e := range c.ix.pairs[c.r[i]] {
		ctx := toulmin.NewContext()
		ctx.Set(rule.KeyMark, m)
		v, why := evaluate(e.g, ctx, c.trace)
		if c.trace {
			notes = append(notes, fmt.Sprintf("  · %s\t%s\t%.2f\t%s\t열린 기호 %q", string(c.r[i]), e.name, v, noteOf(v, why), way))
		}
		if v <= 0 {
			continue
		}
		stood, next := readings(e, c.r[i], row, m, stack, at, mate, v)
		candidates, after = append(candidates, stood...), append(after, next...)
	}
	return candidates, after, notes
}
