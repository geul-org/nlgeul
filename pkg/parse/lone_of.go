//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what loneOf — a whole unit read as the markers of tail t alone: a word with no stem, marked as attaching to the unit before, its verdict no higher than a new word's (its stem is not a word this unit shows), and for a predicate's tail (+으+니, +다) no higher than the graph apartTailName gives (the stem before it would end its unit with no closing), nor than its pieces', and its preference their sum less the cost of a word's structure with one piece that leaves no trace (the stem, which is in another unit)
package parse

import "math"

func (sc *scan) loneOf(t tail, end int) step {
	e := step{end: end, word: Eojeol{End: end, Attach: true}, verdict: sc.ix.unknown}
	if tailClass(t.pieces)&predTails != 0 {
		e.verdict = sc.ix.apartTail
	}
	e.pref = -sc.ix.structure(0, append([]piece{{unseen: true}}, t.pieces...))
	for _, p := range t.pieces {
		hidden, shown := hiddenOf(p.text)
		e.word.Parts = append(e.word.Parts, Part{Text: shown, Hidden: hidden, Name: partName(p.names, shown), Unseen: p.unseen, Written: p.wrote})
		e.verdict, e.pref = math.Min(e.verdict, p.verdict), e.pref+p.pref
	}
	e.sig = e.word.String()
	return e
}
