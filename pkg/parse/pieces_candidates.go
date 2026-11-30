//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what piecesCandidates — the candidate of a stem that is a name bound by hyphens read as its pieces (boundPieces): one candidate named boundPiecesKind whose verdict is the least of its runs' read alone (pieceVerdict); none for another stem or where a run does not stand
package parse

import (
	"math"
	"strings"
)

// The candidate stands beside the readings of the whole name (h-Cat[:열:붙임],
// a new word): the user's decision of 2026-11-30 that such a name is
// also read as its pieces.
func (ix *index) piecesCandidates(stem string) []kindCandidate {
	pieces := boundPieces(stem)
	if pieces == nil {
		return nil
	}
	v := 1.0
	for _, p := range pieces {
		v = math.Min(v, ix.pieceVerdict(strings.TrimPrefix(p, "*")))
	}
	if v <= 0 {
		return nil
	}
	return []kindCandidate{{0, boundPiecesKind, v}}
}
