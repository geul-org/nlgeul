//ff:func feature=parse type=reader control=sequence
//ff:what keptAt — the candidates that end at q where a sign between letters stands: those kept at q, and those that end with a word of no markers there (a sign shows the boundary, so none is held back for its place, whole with shown); worked out once for each place; at the unit's first place (a slash the unit begins with: headSlash) they are the candidates the unit begins from, as they are
package parse

func (sc *scan) keptAt(best [][]*path, q int) []*path {
	if got, ok := sc.kept[q]; ok {
		return got
	}
	if q == 0 {
		return best[0]
	}
	got := sc.settle(sc.whole(append([]*path{}, best[q]...), best, q, true))
	sc.kept[q] = got
	return got
}
