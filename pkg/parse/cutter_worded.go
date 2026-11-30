//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what worded — the units a span of code makes when its two backticks are read as a pair that opens and closes, as quotation marks are, and what stands between them as words: the letters from the opening backtick at place i to the end of the span's unit cut as a sentence is (at spaces and at signs of a pair), by a cutter of the same sentence in which this span is no span of code and its backticks are told what they are (ticks); the signs between the backticks are read one deeper, and the ways the signs stand open in the sentence are not moved (the cutter is a copy); none when nothing but spaces stands between the backticks, or another backtick stands right before the opening one or right after the closing one (backticks in a row, as the three of a code fence, are no quotation marks)
package parse

import (
	"strings"
	"unicode"
)

func (c *cutter) worded(i, j, end int) []unit {
	if strings.TrimSpace(string(c.r[i+1:j])) == "" || atOf(c.r, i-1) == c.r[i] || atOf(c.r, j+1) == c.r[j] {
		return nil
	}
	sub := &cutter{ix: c.ix, r: c.r, code: map[int]int{}, inside: append([]bool{}, c.inside...), open: c.open, trace: c.trace, ticks: map[int]string{i: openName, j: shutName}}
	for k := i; k <= j; k++ {
		sub.inside[k] = false
	}
	var out []unit
	for k := i; k < end; {
		if unicode.IsSpace(c.r[k]) {
			k++
			continue
		}
		u, next := sub.next(k)
		out, k = append(out, u), next
	}
	return out
}
