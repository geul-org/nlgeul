//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what otherStretches — the other reading of a span of code as stretches: each unit its letters make read as words between two backticks that open and close (unit.others) is read to its end, and its stretches are laid at their places in the letters of the span's unit (the spaces between the words counted); given are those up to the place where the span's own first stretch ends (limit: the signs after the letters are sent once, as the span's unit reads them), nil when no stretch ends there
package parse

import "unicode"

func otherStretches(ix *index, u unit, limit int, stats *netStats) []otherStretch {
	var out []otherStretch
	letters := []rune(u.text)
	at := 0
	for _, part := range u.others {
		from := at
		for at < len(letters) && unicode.IsSpace(letters[at]) {
			at++
		}
		out = append(out, laidFrom(drained(newUnitReader(ix, part, false, stats)), at, at == from)...)
		at += len([]rune(part.text))
	}
	return upTo(out, limit)
}
