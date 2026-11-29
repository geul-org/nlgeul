//ff:func feature=parse type=helper control=sequence
//ff:what signPartName — the name of a part that stands for a sign's letters: the name as nameOf reads it (기호:쉼표 is the kind 기호 and the form 쉼표), except the plain number name, which numberNameOf makes from the letters
package parse

func signPartName(name, text string) Name {
	if name == numName {
		return nameOf(numberNameOf(text))
	}
	return nameOf(name)
}
