//ff:func feature=parse type=reader control=sequence
//ff:what dropsApart — may a whole unit be read as a tail after the copula's dropped stem, written apart from the word the stem follows (Feature 라는: +(이)+라는, "…" 라 함은: +(이)+라): only in the scan that reads the unit as markers of the unit before (attach), for a tail that covers the unit from its first letter with no piece fused into a stem, and only before the quoting closings the stem is dropped before whatever the word before is (droppableNew: 라, 라는, 라며, 라면서, 라니), for the word before is in another unit and nothing here tells whether it is a nominal of the word table
package parse

import "slices"

func (sc *scan) dropsApart(t tail) bool {
	return sc.attach && t.start == 0 && t.base == 0 && slices.Contains(droppableNew, sc.ix.afterCopula(t))
}
