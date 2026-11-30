//ff:type feature=parse type=model
//ff:what stemCandidate — one candidate of the stem of a word: the stem as it is printed and looked up, the kind, name and verdict it stands with (the verdict is 0 for a new word, and the name empty or, for one guessed an adverb, 추정:부사), and the letters it is written with when it is written wrong
package parse

type stemCandidate struct {
	kindCandidate
	stem  string
	wrote string
}
