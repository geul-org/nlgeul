//ff:func feature=parse type=helper control=sequence
//ff:what prefixKinds — the kinds the graph of a prefix is told of the word after it, a word made with its stem as the first part: for a prefix of numbers a nominal's when the stem is named as a number or an order is (not a number written with a point), none otherwise; for a prefix of words the kind the stem stands as when it is a nominal or a predicate's stem of the word table (named 열쇠, the table has the letters in that kind), of two syllables or more or, for a prefix that takes it, a predicate's stem of one syllable; none otherwise
package parse

func (ix *index) prefixKinds(p prefix, e step) int {
	stem := e.word.Parts[0]
	if p.takes == prefixNumber && (stem.Name.Kind == nameOf(orderName).Kind || (numberName(stem.Name) && !pointed(stem.Name.kindForm(), stem.Text))) {
		return kindNominal
	}
	kind := e.kind & (kindNominal | kindVerb | kindAdj)
	if p.takes != prefixWord || stem.Name.Kind != keyKind || ix.lex[stem.Text].kinds&kind == 0 {
		return 0
	}
	if len([]rune(stem.Text)) < 2 && (!p.short || kind&(kindVerb|kindAdj) == 0) {
		return 0
	}
	return kind
}
