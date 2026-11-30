//ff:func feature=parse type=reader control=sequence
//ff:what guessHidden — the candidate of a stem no table lists read as a name hidden behind a consonant letter (hideConsonantName): one, with no verdict of its own (the new word's graph judges it), for one consonant letter with the title 씨 written onto it (hiddenTitle: ㄱ씨) before particles, the copula or nothing; none before a predicate's tail and for any other stem
package parse

// The candidate stands before the new word of the same letters, as a
// sign written for what is kept back stands first where it is written
// onto letters (△△동); the new word stays a candidate behind it.
func guessHidden(stem string, tail int) []stemCandidate {
	if tail&predTails != 0 || !hiddenTitle(stem) {
		return nil
	}
	return []stemCandidate{{kindCandidate{name: hideConsonantName}, stem, ""}}
}
