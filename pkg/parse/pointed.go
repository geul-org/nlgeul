//ff:func feature=parse type=helper control=sequence
//ff:what pointed — is a stem, by its name and its letters, a number written with a point (3.5): it is named 수:십진 as a run of digits is, and the point in its letters tells the two apart
package parse

import "strings"

func pointed(name, text string) bool {
	return name == decimalName && strings.Contains(text, ".")
}
