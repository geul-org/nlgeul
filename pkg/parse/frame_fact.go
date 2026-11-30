//ff:func feature=parse type=helper control=sequence
//ff:what frameFact — the fact a candidate of a sign read only at the two ends of a word (barEnds) stands on: the first letter of such a word for an opening candidate (MarkFrameOpen), the last for a closing one (MarkFrameShut)
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func frameFact(name string) int {
	if name == openName {
		return rule.MarkFrameOpen
	}
	return rule.MarkFrameShut
}
