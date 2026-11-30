//ff:func feature=parse type=helper control=sequence
//ff:what numberStem — is a stem a number: a stem named 수 (but not one written with a point, 3.5: pointed), or whose letters are Sino-Korean or native numerals (before a unit)
package parse

func numberStem(p Part) bool {
	return p.Stem && ((numberName(p.Name) && !pointed(p.Name.kindForm(), p.Text)) || sinoTokens(p.Text) > 0 || nativeTokens(p.Text) > 0)
}
