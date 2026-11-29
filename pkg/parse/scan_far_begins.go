//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what farBegins — the places before lo (farther from e than a new word's stem may be) from which a word that is not a new word may begin that ends at e: a key of the tables as it stands or with its last letter taken off, and the first word of a stem of words bound by a sign (boundBegins), the head of the unit (a sign of a pair or a span of code) whose word is not read as a new word; the place where initials written with full stops that end at e begin (initialsStart: J.A.R.V.I.S., read as a run of Latin letters); every place from which a candidate that is no new word can stand, and no more than that is needed: a place that is in them and stands for none only gives the new word, which is not made there
package parse

import "slices"

func (sc *scan) farBegins(e, lo int) []int {
	var out []int
	if e == sc.head && e > 0 && lo > 0 {
		out = append(out, 0)
	}
	for b := max(0, e-sc.ix.keyMax); b < lo; b++ {
		if !sc.inside[b] && sc.farKey(b, e) {
			out = append(out, b)
		}
	}
	out = append(out, sc.boundBegins(e, lo)...)
	if b := initialsStart(sc.s[:e], e); b >= 0 && b < lo && !sc.inside[b] {
		out = append(out, b)
	}
	slices.Sort(out)
	return slices.Compact(out)
}
