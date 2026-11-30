//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what knownCandidates — the ways a stem is a known word with what follows it, one for each kind a table gives it whose graph lets it stand (and each with that kind's verdict); none when no table has it, or no kind of it takes that tail; the kind's graph is told whether the stem's word is the whole of its unit (sole) whether the stem is an auxiliary verb's written right after the 어/아 form of its main verb with a predicate tail (conn), whether it begins right after a number with the letters of a unit and a word written after a unit (unit),, whether it is the dependent noun 것 or 거 written right after a modifying closing (bound), and whether it is a main verb's stem that begins its unit with an auxiliary verb written onto its 어/아 form (main), and whether it is read from a shortened form of speech that the standard does not take (clipped); the graph is told the kinds the tables give the stem too
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

// Without a word table only the closed-set words are known, under
// their own names, when their set takes what follows them (an
// auxiliary verb's stem does not stand alone, a determiner takes no
// slot or closing); 이, 그 and 저 before particles or the copula are
// named as the pronouns they are there; a word in two sets is read once
// for each. In the first layer a stem of the table is known whatever
// follows. From the second layer on each kind's graph judges the stem. A
// closed-set word is named by its set only when it stands as that set's
// kind: 이 before a particle stands as the table's noun, not as the
// determiner, and is named so. A closed-set word the word table lists as
// a kind that stands too is read under the table's name as well (수 as
// 수[ko:의존명사:수] and 수[ko:열쇠:체언]).
func (ix *index) knownCandidates(stem string, tail int, sole, conn, unit, bound, main, clipped bool) []kindCandidate {
	c := ix.words[stem]
	if ix.layers == layerNone {
		return ix.setCandidates(c, stem, tail)
	}
	w := ix.lex[stem]
	passed, vs := 0, make([]float64, len(kindOrder))
	for i, k := range kindOrder {
		if (ix.closed[stem]|w.kinds)&k == 0 {
			continue
		}
		vs[i] = 1.0
		if ix.layers >= layerKind {
			vs[i] = ix.stemVerdict(k, rule.Piece{Form: stem, Tail: tail, Stem: ix.closed[stem] | w.kinds, Count: countOf(w, k, i), Sole: sole, Conn: conn, UnitWord: unit, Bound: bound, Main: main, Clipped: clipped})
		}
		if vs[i] > 0 {
			passed |= k
		}
	}
	if passed == 0 {
		return nil
	}
	return passedCandidates(c, passed, w.kinds, vs)
}
