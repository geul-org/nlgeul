//ff:func feature=parse type=reader control=sequence
//ff:what slashed — the units a unit of two runs of Latin letters and digits joined by one slash makes when the slash is read as the sign between two words (VR/AR as VR, / and AR: "VR or AR", beside the path VR/AR): the first run, the slash alone, and the second run with what is written onto it; nil for any other unit (slashAt)
package parse

func (c *cutter) slashed(i, end int) []unit {
	at := slashAt(c.r[i:end])
	if at < 0 {
		return nil
	}
	return []unit{c.piece(i, i+at), c.piece(i+at, i+at+1), c.piece(i+at+1, end)}
}
