//ff:func feature=parse type=helper control=sequence
//ff:what numberName — is a name the name of a number: the kind 수 whatever way the number is written (but not the names of numbers a sign joins into a date, a time, a range or a ratio: joinedForms), and the names a shape gives (원:수, 괄호:수, 특수:로마자)
package parse

import "slices"

func numberName(n Name) bool {
	return (n.Kind == numName && !slices.Contains(joinedForms, n.Form)) || slices.Contains(shapeNumberNames, n.kindForm())
}
