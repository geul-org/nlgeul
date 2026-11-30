//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what kindNamed — the kind of kindOrder whose label (kindLabel) is the one given: 체언 is the nominal kind; false for a label of no kind
package parse

func kindNamed(label string) (int, bool) {
	for _, k := range kindOrder {
		if kindLabel[k] == label {
			return k, true
		}
	}
	return 0, false
}
