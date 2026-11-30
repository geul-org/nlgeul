//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what piecesParts — the contests of a unit with each word whose stem is a name bound by hyphens read as its pieces (one part named boundPiecesKind) given those pieces in its place (piecesWord); the order of the branches and what they hold are kept, and nothing is changed in the contests given
package parse

func (ix *index) piecesParts(contests []Contest) []Contest {
	out := make([]Contest, len(contests))
	for i, c := range contests {
		out[i] = c
		out[i].Branches = make([]Branch, len(c.Branches))
		for k, br := range c.Branches {
			out[i].Branches[k] = br
			out[i].Branches[k].Words = make([]Eojeol, len(br.Words))
			for n, w := range br.Words {
				out[i].Branches[k].Words[n] = ix.piecesWord(w)
			}
		}
	}
	return out
}
