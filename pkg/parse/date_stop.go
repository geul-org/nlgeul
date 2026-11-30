//ff:func feature=parse type=reader control=sequence
//ff:what dateStop — the candidate of a stem from b to end that is a date written with full stops, the full stop right after its last number with it (dateStopStart: 2005.3.1., 2013.10.): the atom of the numbers that begins at b ends right before that full stop and is named a date (dateName), and the stem is read as that date with the number's verdict; nothing when the stem is no such date
package parse

import "slices"

func (sc *scan) dateStop(b, end int) []markCandidate {
	a, ok := sc.atoms[b]
	if !ok || a.end != end-1 || !slices.Contains(a.names, dateName) || dateStopStart(sc.s, end) != b {
		return nil
	}
	return []markCandidate{{dateName, sc.ix.number}}
}
