//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what addMisfitSuffixes — with a word table, one more entry for each suffix read after a nominal that the final consonant of the word before it chooses (률, 율: misfitAfter), read where the other form of its pair is the right one (출산+률, 보장+율): the name is the suffix's own, the graph rebuts the candidate (markerGraph, forceMisfit), and the word before it must pass the graph of a suffix (suffixGate); a suffix that attaches anywhere (당, 사, 용) has no pair and no such reading
package parse

// A suffix of a pair written with the other form of its pair is a
// spelling against the norm (「한글 맞춤법」 제11항 붙임 1), not another
// word, as a particle written so is (addMisfit): it is named as it is
// written, stands only where its own form does not fit, and is lowered
// there, so that a reading within the norm comes first where there is
// one.
func (ix *index) addMisfitSuffixes() {
	for i := range nounSuffixes {
		e := nounSuffixes[i]
		wrong, ok := misfitAfter[e.after]
		if !ok {
			continue
		}
		e.after, e.misfit, e.gate = wrong, true, ix.suffixGate
		ix.add(&e)
	}
}
