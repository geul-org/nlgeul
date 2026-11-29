//ff:func feature=parse type=reader control=sequence
//ff:what underWhole — are the letters from b to the end of a tail read otherwise by the tables, so that no particle is read under their last syllable (underStems): they are a word of the word table or of a closed set as they are written (산, 시간), a fused form the table of contracts lists (건, 껀: read where that table lets it), or the stem with its syllable as it was is a predicate's stem of the word table as well (배운 is 배우+ㄴ)
package parse

import "slices"

func (sc *scan) underWhole(b, end int, stem string) bool {
	written := sc.letters(b, end)
	if _, listed := sc.ix.lex[written]; listed || sc.ix.closed[written] != 0 {
		return true
	}
	if slices.ContainsFunc(sc.ix.contracts, func(c contract) bool { return c.form == written }) {
		return true
	}
	return sc.ix.lex[stem].kinds&(kindVerb|kindAdj) != 0
}
