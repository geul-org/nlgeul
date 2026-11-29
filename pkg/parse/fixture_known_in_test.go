//ff:func feature=parse type=helper control=sequence
//ff:what knownIn — what knownCandidates gives for a stem as a test reads it: the names of its candidates joined with "," and the best verdict (an empty string and 0 for none)
package parse

func knownIn(ix *index, stem string, tail int, sole bool) (string, float64) {
	return candidatesIn(ix.knownCandidates(stem, tail, sole, false, false, false, false, false))
}
