//ff:func feature=parse type=reader control=sequence
//ff:what codeReader — begin to read a unit of two readings (a span of code; two runs joined by one slash, read the same way: the unit as it is, a path, and its other units, the two runs and the slash between), here told of a span of code: the unit is read to its end as a span of code (the backticks with what is between them one piece, plainReader), and its first stretch is given the stretches the same letters make read as words between two backticks that open and close (otherStretches) and which reading it leans to (wordsLean), so that the region made of it holds both (unitStretch.region); the other stretches of the unit (the signs after its letters) are as they were; the unit is read as before when it reads into no stretch or a window cut its first stretch off
package parse

func codeReader(ix *index, u unit, trace bool, stats *netStats) *unitReader {
	r := plainReader(ix, u, trace, stats)
	out := &unitReader{queue: drained(r)}
	out.notes = r.take()
	if len(out.queue) == 0 || out.queue[0].redo != nil {
		return out
	}
	out.queue[0].others = otherStretches(ix, u, len([]rune(out.queue[0].contest.Text)), stats)
	out.queue[0].leans = wordsLean(u)
	return out
}
