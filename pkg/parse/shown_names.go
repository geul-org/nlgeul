//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what shownNames — the candidates of a sign as an atom is named with them: without the sign, as shownAs names what is left (a thousands separator a number, 날짜 수:날짜, 경로 열:경로), and a sign at a number's front as headShown names it (부호:음); a name that comes twice is one candidate, with the higher verdict
package parse

import (
	"slices"
	"strings"
)

func shownNames(candidates []markCandidate) []markCandidate {
	var out []markCandidate
	for _, r := range candidates {
		label, _, _ := strings.Cut(r.name, ":")
		if as, ok := shownAs[label]; ok {
			label = as
		}
		if as, ok := headShown[r.name]; ok {
			label = as
		}
		i := slices.IndexFunc(out, func(o markCandidate) bool { return o.name == label })
		if i < 0 {
			out = append(out, markCandidate{label, r.v})
			continue
		}
		out[i].v = max(out[i].v, r.v)
	}
	return out
}
