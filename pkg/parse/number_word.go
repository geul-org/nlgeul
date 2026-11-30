//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what numberWord — is a word a number: its stem is a number (numberStem) and the parts after it are none, or greater numbers and the approximation 여 (overName) only
package parse

func numberWord(e Eojeol) bool {
	if !numberStem(stemPart(e)) {
		return false
	}
	for _, p := range tailParts(e) {
		if !bigPart(p) && p.Name != nameOf(overName) {
			return false
		}
	}
	return true
}
