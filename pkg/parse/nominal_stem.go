//ff:func feature=parse type=helper control=selection
//ff:what nominalStem — is a stem a nominal: the word table's 체언, a dependent noun, a pronoun, a number (a decimal number too: 3.5), or a word no table names (a new word, with no name or guessed a nominal or a predicate's: read on as it was before a guess named it; one guessed an adverb is not); a part that is no stem is none
package parse

func nominalStem(p Part) bool {
	switch {
	case !p.Stem:
		return false
	case p.Name == (Name{}), guessStem(p) && p.Name != nameOf(guessAdvName), bareOrKept(p):
		return true
	case p.Name.Kind == "열쇠":
		return p.Name.Form == "체언"
	}
	return p.Name.Kind == "의존명사" || p.Name.Kind == "대명사" || numberName(p.Name)
}
