//ff:func feature=parse type=reader control=sequence
//ff:what apart — may a tail be read as the markers of a word that stands in the unit before: a tail with no graph for the word before it always; a tail whose graph asks that word to be a nominal of the word table (a suffix read after a nominal) or a nominal or an adverb of it (a particle written as it is spoken: spoken) only where the letters are written right onto a sign of a pair that may close, for what such a sign closes is written onto the nominal the markers belong to (‘표’+용[ko:접미:용], (왕)+루[ko:부사격:로])
package parse

// The graph cannot be asked here: the word it would judge is not in
// this unit. Written after a space such a marker is not read alone,
// since its letters are common as words of their own (두, 루, 용, 사);
// right onto a closing sign it is written as a standard particle is
// (’+가[ko:주격:가]), and the candidates of the letters as a word stay
// beside it.
func (sc *scan) apart(t tail) bool {
	if t.gate == nil {
		return true
	}
	return sc.shut && (t.gate == sc.ix.nominal || t.gate == sc.ix.spoken || t.gate == sc.ix.suffixGate)
}
