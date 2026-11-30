//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what stopAt — the full stop, the dots, the ellipsis (…) or the comma that end at j inside a unit, the mark that closes the words before it (가,나 → 가 ,[:기호:쉼표] 나: a word of its own, stopWords): where it starts and a piece for each candidate that stands, with that candidate's verdict; dots and ellipses in a row are one mark, read at the run's end, and commas in a row are read one by one (oneSigns: 가,,나 → 가 , , 나); not the full stop kept at the unit's end with the initials before it (endStop: it is a word of its own there)
package parse

import "strings"

// The piece costs nothing in preference: the tables give it no count,
// and it is not a syllable of a stem. Something must stand before it in
// the unit: a sign at a unit's edge is sent up on its own (signContests).
func (sc *scan) stopAt(j int) ([]piece, int) {
	if j < 1 || !strings.ContainsRune(stopSigns, sc.s[j-1]) || sc.endStop(j) {
		return nil, 0
	}
	one := strings.ContainsRune(oneSigns, sc.s[j-1])
	if !one && j < len(sc.s) && sc.s[j] == sc.s[j-1] {
		return nil, 0
	}
	start := j - 1
	for !one && start > 0 && sc.s[start-1] == sc.s[j-1] {
		start--
	}
	if start == 0 {
		return nil, 0
	}
	var out []piece
	for _, r := range sc.judgeMark(sc.ix.marks[sc.s[j-1]], sc.stopFacts(start, j), string(sc.s[start:j])) {
		out = append(out, piece{text: string(sc.s[start:j]), names: r.name, verdict: r.v})
	}
	return out, start
}
