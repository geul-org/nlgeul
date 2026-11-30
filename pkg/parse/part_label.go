//ff:func feature=parse type=helper control=sequence
//ff:what Label — what a part is called in a contest's head line: its candidates (with the form it is written in when that is wrong), 새 낱말 for a stem no table knows (named by a guess or not: guessStem), or its letters for signs sent up with no name
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func (p Part) Label() string {
	if p.Stem && p.Name == (Name{}) && len(rule.Trim(p.Text)) == 0 {
		return p.Text
	}
	if (p.Stem && p.Name == (Name{})) || guessStem(p) {
		return newWord
	}
	return corrected(p.Name.String(), p.Written)
}
