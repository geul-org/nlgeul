//ff:func feature=parse type=reader control=sequence
//ff:what piece — the letters from place i to place end of a sentence as a unit of letters with no head: whether it begins an input line, whether a space stands right after it, and what next tells of any unit of letters (gloss, bracketed, the facts of its place in its line)
package parse

import "unicode"

func (c *cutter) piece(i, end int) unit {
	u := unit{first: i == 0 || c.r[i-1] == '\n', text: string(c.r[i:end])}
	u.spaced = end < len(c.r) && unicode.IsSpace(c.r[end])
	u.bracketed = bracketedAt(c.r, i, end)
	u.gloss = max(glossAt(c.r, end), soundAt(c.r, i, end))
	u.facts = c.lineFacts(i, end)
	return u
}
