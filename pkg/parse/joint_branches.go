//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what jointBranches — the candidates of a stretch of one sign at a unit's edge that stand behind its other candidates: the hyphen cut out between two amounts written with no space read as the hyphen that joins them (ix.joints, jointGraph: -[:붙임:-] behind the letters with no name), each with its graph's verdict; none for any other sign or place
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func (sc *scan) jointBranches(text string, m rule.Mark, end int) []Branch {
	var out []Branch
	for _, mk := range sc.judgeMark(sc.ix.joints[[]rune(text)[0]], m, text) {
		out = append(out, lowered(signBranch(Part{Text: text, Name: nameOf(mk.name)}, end), mk.v))
	}
	return out
}
