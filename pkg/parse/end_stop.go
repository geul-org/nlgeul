//ff:func feature=parse type=reader control=sequence
//ff:what endStop — whether place j is the end of a unit whose last letter is the full stop kept with the initials before it (trimmed, initialsStart: U.S.) or with the date written with full stops before it (dateStopStart: 2005.3.1.): that full stop is also read as a word of its own after the letters before it (findMid: U.S and .[:기호:마침표], 2005.3.1[:열:버전] and .[:기호:마침표], as a full stop at a unit's edge is sent up), and not as a piece that closes them (stopAt)
package parse

func (sc *scan) endStop(j int) bool {
	return j == len(sc.s) && (initialsStart(sc.s, j) >= 0 || dateStopStart(sc.s, j) >= 0)
}
