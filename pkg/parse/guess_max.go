//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what guessMax — how many letters a guessed unit may have: as many as the longest unit of the unit table written in Latin letters alone (kbps), 0 for a table with none
package parse

import "strings"

func guessMax(units []string) int {
	longest := 0
	for _, u := range units {
		n := len([]rune(u))
		if n > longest && !strings.ContainsFunc(u, func(c rune) bool { return !isLatinLetter(c) }) {
			longest = n
		}
	}
	return longest
}
