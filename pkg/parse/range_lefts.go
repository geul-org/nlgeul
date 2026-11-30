//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what rangeLefts — what a range sign may be written right after, as tails that end at q: a number and its unit (1월 of 1월~3월: units), and a number and its unit with suffixes written onto the unit (460년경 of 460년경~370년: a chain of suffixes alone that ends at q, read once more after the pieces that follow a number)
package parse

func (sc *scan) rangeLefts(q int) []tail {
	out := sc.units(q, 0, false)
	for _, t := range sc.chains(q, 0, -1) {
		if suffixesOnly(t) {
			out = append(out, joined(sc.units(t.start, 0, false), t.pieces...)...)
		}
	}
	return out
}
