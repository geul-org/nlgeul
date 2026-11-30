//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what particlesOnly — does a tail hold particles alone: every piece is named by a kind of particle (particleKinds: a case particle or an auxiliary particle; no suffix, no closing, no slot, no copula); a tail of no piece does not
package parse

import (
	"slices"
	"strings"
)

func particlesOnly(t tail) bool {
	for _, p := range t.pieces {
		kind, _, _ := strings.Cut(p.names, ":")
		if !slices.Contains(particleKinds, kind) {
			return false
		}
	}
	return len(t.pieces) > 0
}
