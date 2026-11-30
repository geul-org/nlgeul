//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what piecesPref — the preference of a name bound by hyphens read as its pieces: the sum of its runs' own, as of words bound by a hyphen (partsPref); the asterisk of a glob and the hyphens cost nothing, as signs do
package parse

import "strings"

func (ix *index) piecesPref(stem string) float64 {
	var runs []string
	for _, p := range boundPieces(stem) {
		if run := strings.TrimPrefix(p, "*"); run != "" {
			runs = append(runs, run)
		}
	}
	return ix.partsPref(runs)
}
