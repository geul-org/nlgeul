//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what headParticles — the candidates that end at j inside a unit with the letters from the unit's head up to j read as particles written apart from the word before the unit (부터해 → +부터[ko:보조사:부터] and 해 after it, 만해 → +만 and 해): each tail of the scan that reads the unit as markers attaching to the unit before (attach) that covers the letters from the head to j and holds particles alone (particlesOnly: no suffix, no closing, no copula), with no stem, nothing fused and no slot at its head, as a word of markers alone that attaches to the unit before (loneOf), grown from each candidate the unit begins from; a tail whose word before must pass a graph only where apart lets it; not in the first unit of a sentence (nothing stands before it to attach to), not at the unit's end (attached reads the whole unit), not where the unit begins with a sign of a pair or a span of code, nor where only some places may begin a word (starts)
package parse

// The user's decision of 2026-11-30: a particle written apart from the
// word before it (X 부터해 for X부터 해) is read wherever its letters
// begin a unit, whatever the particle and whatever follows it, as the
// whole unit of markers alone is (attached). The words after it are read
// as the rest of the unit is. The word before is judged by the rules of a
// sentence as for a whole unit of markers (apartParticleRule).
func (sc *scan) headParticles(cands []*path, best [][]*path, j int) []*path {
	if sc.attach || sc.first || sc.head != 0 || sc.starts != nil || j >= len(sc.s) {
		return cands
	}
	at := *sc
	at.attach = true
	for _, t := range at.tailsAt(j) {
		if t.start != 0 || t.base != 0 || t.stopped || t.as != "" || t.only != "" || t.shown != "" || slotHeaded(t) || !particlesOnly(t) || !sc.apart(t) {
			continue
		}
		e := at.loneOf(t, j)
		for _, p := range best[0] {
			cands = append(cands, grow(p, e))
		}
	}
	return cands
}
