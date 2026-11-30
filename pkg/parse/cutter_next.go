//ff:func feature=parse type=reader control=selection
//ff:what next — the unit that begins at place i of a sentence and where it ends: a span of code with what is written onto it, and with the units the same letters make when its backticks are read as a pair that opens and closes (others: worded); a sign that cuts the sentence (cutSigns) alone; a sign of a pair, alone when it only opens, with what is written onto it when it may close; else the letters up to the next space, cut sign, sign of a pair or span of code, with the units they make when they are two runs joined by one slash and the slash is read as the sign between two words (others: slashed); the ways the signs may stand open are moved past a sign of a pair; how many Han characters a round bracket right after the unit holds alone is told (glossAt), or how many stand right before the bracket the unit stands alone in (soundAt: 江山[강산]), and whether a unit of letters stands alone in a round bracket written right onto a word (bracketedAt); the facts of the unit's place in its line are told too (lineFacts)
package parse

import "unicode"

func (c *cutter) next(i int) (unit, int) {
	u := unit{first: i == 0 || c.r[i-1] == '\n'}
	end := i + 1
	j, coded := c.code[i]
	candidates, bare, open, notes := c.candidates(i)
	cut, cutNotes := c.cuts(i)
	c.at = i
	switch {
	case coded:
		c.at = j + 1
		u.head, u.name, end = j+1-i, codeName, c.ontoEnd(j+1)
		u.others = c.worded(i, j, end)
	case cut:
		u.notes = cutNotes
	case len(candidates) > 0:
		u.head, u.name, u.candidates, u.bare, u.notes = 1, pairName, candidates, bare, notes
		c.at = i + 1
		end = c.afterSign(i+1, candidates)
		c.open, u.measure = c.opened(i, open)
	default:
		end = c.wordEnd(i + 1)
		u.bracketed = bracketedAt(c.r, i, end)
		u.others = c.slashed(i, end)
	}
	u.text, u.spaced = string(c.r[i:end]), end < len(c.r) && unicode.IsSpace(c.r[end])
	u.gloss = max(glossAt(c.r, end), soundAt(c.r, i, end))
	u.facts = c.lineFacts(i, end)
	return u, end
}
