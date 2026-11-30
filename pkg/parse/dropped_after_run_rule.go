//ff:func feature=parse type=rule control=sequence
//ff:what droppedAfterRunRule — the rule of a sentence "a closing after a run of Latin letters and digits stands on the copula's dropped stem": a candidate one of whose markers is the dropped stem (droppedNames) is preferred when its stem is a run of letters and digits (runName) that the word table given does not list, over the same closing read right on the run; a run the table lists (knownRun: AI[:열:영숫자]+(이)+다) is not spoken of, so that the table's reading of it stays where it was
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

// A run of Latin letters and digits is no predicate's stem (it is a
// name, a word of another script, a code), so a closing written right
// after it is the copula's with the stem left out (Herder라는, value면),
// as it is after a noun of Hangul. With no rule the closing read right
// on the run came first, for the dropped stem's piece costs the
// preference of a short piece. A run the word table lists is read as
// the table's word first (AI[ko:열쇠:체언]+(이)+다) and as the run behind it:
// the rule compares the run's two readings and has no ground to put
// the run before a word of the table, so it does not speak of such a
// run.
func droppedAfterRunRule(lex map[string]word) sentenceRule {
	g, claim := sentenceClaim(ruleDropRun, rule.SelfHas, listed("서술격 이(빠짐)", rule.ListSelfMarks, droppedNames))
	except(g, rule.Listed, whyNotRun, listed("영숫자 열", rule.ListSelfKind, []string{runName}), not).Attacks(claim)
	return sentenceRule{name: ruleDropRun, graph: g, bonus: bonusShortTaken, about: func(n rule.Near) bool {
		_, known := lex[n.Stem]
		return n.Kind == runName && !known && hasMark(n, droppedNames)
	}}
}
