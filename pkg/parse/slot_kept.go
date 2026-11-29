//ff:func feature=parse type=helper control=sequence
//ff:what slotKept — where the letters of a unit that are read end when the sign right after them is the closing curly bracket of a name written as a part of a path ({id} right after a slash, its opening bracket among the letters read: /users/{id}, ~/a/{id}/): the bracket is a letter of the path and is kept; elsewhere the end as it is
package parse

func slotKept(all []rune, from, to int) int {
	if atOf(all, to) != '}' {
		return to
	}
	if open, _ := braceSpan(all, to); open > from && all[open-1] == '/' {
		return to + 1
	}
	return to
}
