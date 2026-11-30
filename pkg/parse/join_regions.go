//ff:func feature=parse type=helper control=sequence
//ff:what joinRegions — one region of two readings of the same letters, each a region of its own: a span of code (one node, the backticks with what is between them) and the same letters read as words between two backticks that open and close (chainRegions); the nodes of both, the first reading's first, each with its own links (no way crosses from one to the other), a way of cutting it a way of either, as many ways as both have together; when the second reading leans (the letters between the backticks hold a Hangul syllable), the walks of the first are kept back until the region's first way is made (late, fed), so the best way of the words comes first and the span of code second, whatever their lambdas; the first reading alone when the second is nil
package parse

import "math/big"

func joinRegions(code, words *region, leans bool) *region {
	if words == nil {
		return code
	}
	base := len(code.nodes)
	rg := &region{
		span:    code.span,
		nodes:   append(append([]Node{}, code.nodes...), words.nodes...),
		next:    append(append([][]int{}, code.next...), shiftLinks(words.next, base)...),
		member:  func(spans []Span) bool { return code.member(spans) || words.member(spans) },
		ways:    new(big.Int).Add(code.ways, words.ways),
		clashes: code.clashes + words.clashes,
		notes:   append(append([]string{}, code.notes...), words.notes...),
	}
	if leans {
		rg.late = regionBegins(code)
	}
	rg.best = bestOf(rg.nodes)
	rg.rest = restOf(rg.best, rg.next)
	rg.start()
	return rg
}
