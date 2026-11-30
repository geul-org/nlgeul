//ff:func feature=parse type=reader control=selection
//ff:what newUnitReader — begin to read one unit: a sign of a pair with letters written onto it is read in two (ontoReader); a unit whose letters also make units of another reading (unit.others: a span of code read as words between two backticks, two runs joined by one slash read as two words and the slash) is read with both readings (codeReader); any other unit as the signs before its letters, the letters by the net and the signs after, worked out only as stretches are asked for (plainReader)
package parse

func newUnitReader(ix *index, u unit, trace bool, stats *netStats) *unitReader {
	switch {
	case u.name == pairName && u.head < len([]rune(u.text)):
		return ontoReader(ix, u, trace, stats)
	case len(u.others) > 0:
		return codeReader(ix, u, trace, stats)
	}
	return plainReader(ix, u, trace, stats)
}
