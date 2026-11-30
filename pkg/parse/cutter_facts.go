//ff:func feature=parse type=reader control=sequence
//ff:what facts — the facts of the sign at place i of a sentence that do not hang on what stands open: what stands right on each side, whether a space or the sentence's edge stands on both sides, whether a hyphen or an equals sign stands right next to it, whether a mark that ends a sentence stands right before it (endMarks; a full stop right after a digit is a number's: 2."), where a quotation mark is written (sides), and whether it stands at an end of a word the same sign stands at both ends of (framed)
package parse

import (
	"strings"
	"unicode"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (c *cutter) facts(i int) rule.Mark {
	left, right := atOf(c.r, i-1), atOf(c.r, i+1)
	m := rule.Mark{Left: sideOf(string(left)), Right: sideOf(string(right)), Run: 1}
	if left == 0 {
		m.Left = 0
	}
	if right == 0 {
		m.Right = 0
	}
	if (left == 0 || unicode.IsSpace(left)) && (right == 0 || unicode.IsSpace(right)) {
		m.Facts |= rule.MarkApart
	}
	if (left != 0 && strings.ContainsRune(arrowSigns, left)) || (right != 0 && strings.ContainsRune(arrowSigns, right)) {
		m.Facts |= rule.MarkArrow
	}
	if left != 0 && strings.ContainsRune(endMarks, left) && !(left == '.' && unicode.IsDigit(atOf(c.r, i-2))) {
		m.Facts |= rule.MarkAfterStop
	}
	m.Facts |= c.sides(i) | c.framed(i)
	return m
}
