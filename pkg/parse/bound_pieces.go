//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what boundPieces — the pieces of a name bound by hyphens, read one by one: each piece between two hyphens is a run of Latin letters and digits, the asterisk of a glob alone, or such an asterisk at the head of a run (*WORD); two pieces or more, none empty, and not every piece digits alone (a range, a minus, a telephone number or a date: 10-20, 2005-03-01); nil for any other stem
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func boundPieces(stem string) []string {
	pieces := strings.Split(stem, "-")
	if len(pieces) < 2 {
		return nil
	}
	digits := true
	for _, p := range pieces {
		run := strings.TrimPrefix(p, "*")
		if p == "" || strings.IndexFunc(run, func(r rune) bool { return !rule.RunRune(r) }) >= 0 {
			return nil
		}
		digits = digits && run != "" && run == p && strings.IndexFunc(run, func(r rune) bool { return r < '0' || r > '9' }) < 0
	}
	if digits {
		return nil
	}
	return pieces
}
