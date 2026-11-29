//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what known — is a stem a known word with what follows it: the best verdict among its candidates (knownCandidates), 0 when it has none
package parse

func (ix *index) known(stem string, tail int, sole bool) float64 {
	best := 0.0
	for _, r := range ix.knownCandidates(stem, tail, sole, false, false, false, false, false) {
		best = max(best, r.v)
	}
	return best
}
