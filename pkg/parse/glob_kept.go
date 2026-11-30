//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what globKept — where a unit's core begins when the asterisk of a glob right before it begins a name bound by hyphens (*-LENGTH-*WORD: the letters from the asterisk up to the first that is no letter of a piece, a hyphen or an asterisk, are pieces bound by hyphens, boundPieces): the asterisk is kept; else where it began (to is where the core ends)
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func globKept(all []rune, from, to int) int {
	if from < 1 || all[from-1] != '*' {
		return from
	}
	end := from
	for end < to && (rule.RunRune(all[end]) || all[end] == '-' || all[end] == '*') {
		end++
	}
	if boundPieces(string(all[from-1:end])) == nil {
		return from
	}
	return from - 1
}
