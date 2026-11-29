//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what bareStems — the candidates of a stem that is a predicate's of the word table and ends its unit with nothing after it (주, 내 of 해내): one for each of verb and adjective the table gives it, named as the table's kind (열쇠:동사), with the verdict of the graph openStemName, a new word's, and the kind that stands behind the words of the word table (kindBehind: 보 the noun before 보 the verb's stem); with a piece on the stem, before the unit's end, for a stem a piece is fused into, without a word table, or in a layer where no kind's graph judges a stem (every stem of the table stands there whatever follows) none
package parse

// The closing of such a stem is written in the next unit (해내 듯) or
// left out (a child's 밥 주): only the place tells it, the end of the
// unit, where any word may end.
func (sc *scan) bareStems(stem string, t tail) []kindCandidate {
	if !sc.ix.lexed || sc.ix.layers < layerKind || len(t.pieces) > 0 || t.start != len(sc.s) || t.base != 0 {
		return nil
	}
	var out []kindCandidate
	for _, kind := range []int{kindVerb, kindAdj} {
		if sc.ix.lex[stem].kinds&kind != 0 {
			out = append(out, kindCandidate{kindBehind, keyKind + ":" + kindLabel[kind], sc.ix.openStem})
		}
	}
	return out
}
