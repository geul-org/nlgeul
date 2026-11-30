//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what signNamesFlat — every name of the table of signs (signNames) in one list, those with a form and those the code completes (the heading)
package parse

func signNamesFlat() []string {
	var out []string
	for _, signs := range signNames {
		out = append(out, signs...)
	}
	return out
}
