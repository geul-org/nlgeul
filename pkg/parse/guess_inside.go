//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what guessInside — how many runs cut in two by a guess (guessCut: 1688BU) a stem from b to end holds whole: each was one token before the guess and is counted as one still (tokens); a run whose digits are joined onto a number before them (1,688BU) or onto a sign at the number's front is not counted, as its number is no atom that begins with the run
package parse

func (sc *scan) guessInside(b, end int) int {
	n := 0
	for start, last := range sc.wide {
		cut, ok := sc.guess[last]
		if ok && b <= start && last <= end && sc.atoms[start].end == cut {
			n++
		}
	}
	return n
}
