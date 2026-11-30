//ff:func feature=parse type=reader control=sequence
//ff:what guessAdverbs — the candidate of a stem no table lists read as an adverb guessed by its shape (guessAdvName): one, with no verdict of its own (the new word's graph judges it, as it does the new word of the same letters), for a stem with nothing after it whose letters are a run of Hangul syllables written twice (twiceRun); none for any other stem
package parse

// Most words of the word table whose letters are two or more syllables
// written twice are adverbs (words that mimic a sound or a look), far
// more than among words at large; a name may have the same shape, so
// the candidate is added beside the nominal's and does not take its
// place.
func guessAdverbs(stem string, t tail) []stemCandidate {
	if len(t.pieces) > 0 || !twiceRun(stem) {
		return nil
	}
	return []stemCandidate{{kindCandidate{name: guessAdvName}, stem, ""}}
}
