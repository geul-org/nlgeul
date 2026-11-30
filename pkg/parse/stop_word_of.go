//ff:func feature=parse type=helper control=sequence
//ff:what stopWordOf — is a word one full stop read as a word of its own (stopWord: .[:기호:마침표])
package parse

func stopWordOf(w Eojeol) bool {
	return len(w.Parts) == 1 && w.Parts[0].Text == "." && w.Parts[0].Name == nameOf(stopName)
}
