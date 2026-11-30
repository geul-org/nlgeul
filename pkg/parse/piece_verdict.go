//ff:func feature=parse type=rule control=sequence
//ff:what pieceVerdict — how well one run of a name bound by hyphens stands read alone: a run of digits as a number, any other as a known word or a run of Latin letters and digits no table lists (partVerdict); the asterisk of a glob, no run, stands at 1
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (ix *index) pieceVerdict(run string) float64 {
	if run == "" {
		return 1
	}
	if strings.IndexFunc(run, func(r rune) bool { return r < '0' || r > '9' }) < 0 {
		return ix.number
	}
	return ix.partVerdict(run, rule.TailBare)
}
