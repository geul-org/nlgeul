//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what changedCandidates — a tail read once more for each stem of the word table that the stem letters are a changed form of, when the tail begins with what that change happens before and the stem takes the tail; a change the standard does not take (clippedKinds) marks the tail so (clipped)
package parse

func (sc *scan) changedCandidates(out []tail, stem string, t tail) []tail {
	for _, a := range sc.ix.alts[stem] {
		if v := sc.ix.known(a.stem, tailClass(t.pieces), false); v > 0 && irrHeads[a.kind]&t.head != 0 && (t.irr == 0 || t.irr == a.kind) {
			read := t
			read.shown, read.irr, read.clipped = a.stem, 0, a.kind&clippedKinds != 0
			out = append(out, read)
		}
	}
	return out
}
