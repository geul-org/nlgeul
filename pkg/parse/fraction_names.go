//ff:func feature=parse type=helper control=sequence
//ff:what fractionNames — the names of a number's atom with the name of a fraction (fractionKind) kept only when the atom's letters are two numbers and one slash (fractionSides): on other letters a slash joined (1/3~4, 1/2-3/4) the fraction is no candidate, and the other names stand as they are; the list given is not changed
package parse

import "slices"

func fractionNames(names []string, text string) []string {
	if _, _, ok := fractionSides(text); ok {
		return names
	}
	return slices.DeleteFunc(slices.Clone(names), func(n string) bool { return n == fractionKind })
}
