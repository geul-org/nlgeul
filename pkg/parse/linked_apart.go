//ff:func feature=parse type=reader control=sequence
//ff:what linkedApart — the tail that begins a unit with the link vowel 으 right before some pieces, in a unit read as markers written apart from their word (으니 after 되었: +으+니): the stem and what it ends in are in the unit before, so the link vowel's graph is asked with no letter before it
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

// eu is the piece of the link vowel with no verdict yet, ps the pieces
// after it and after the name of the first.
func (sc *scan) linkedApart(eu piece, ps []piece, after string) []tail {
	eu.verdict = sc.judge(sc.ix.eu, 0, 1, rule.Piece{Form: "으", HasStem: true, Next: -1, After: after})
	if eu.verdict <= 0 {
		return nil
	}
	return []tail{{start: 0, pieces: append([]piece{eu}, ps...), head: headEuForm}}
}
