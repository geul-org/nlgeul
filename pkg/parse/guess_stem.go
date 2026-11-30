//ff:func feature=parse type=helper control=sequence
//ff:what guessStem — is a part a stem no table lists that is named by a guess (the kind 추정: 추정:체언, 추정:용언, 추정:부사); such a stem is a new word, called and told to the rules of a sentence as a stem with no name is
package parse

func guessStem(p Part) bool {
	return p.Stem && p.Name.Kind == guessKind
}
