//ff:func feature=parse type=helper control=sequence
//ff:what pathRune — may a letter stand right before or after a slash that joins the names of a path: a name's letter (nameRune), or a curly bracket around the name of a part to be filled in (slotBraces: pkg/{name}/main.go)
package parse

import "strings"

func pathRune(r rune) bool {
	return nameRune(r) || strings.ContainsRune(slotBraces, r)
}
