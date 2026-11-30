//ff:func feature=parse type=reader control=sequence
//ff:what plainReader — begin to read one unit that is not a sign of a pair with letters written onto it: the signs before its letters, the letters by the net, the signs after, and its trace when asked for; the letters are worked out only as stretches are asked for (next)
package parse

func plainReader(ix *index, u unit, trace bool, stats *netStats) *unitReader {
	r := &unitReader{}
	sc := unitScan(ix, u)
	if trace {
		r.notes = append(r.notes, u.notes...)
		sc.trace = &r.notes
	}
	lead, trail, at := edgesOf(u, sc.s)
	r.queue = stretchesOf(sc.signContests(u, lead, 0, false))
	r.run = newNetRun(sc, u, true, nil, stats)
	r.after = func() []unitStretch { return stretchesOf(sc.signContests(u, trail, at, true)) }
	return r
}
