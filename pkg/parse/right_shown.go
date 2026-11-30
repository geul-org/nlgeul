//ff:func feature=parse type=helper control=sequence
//ff:what rightShown — a closing as it is printed in the place of a closing written wrong: its form, with the final consonant it puts under the syllable before it in brackets first ((ㄹ)게)
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func rightShown(e *entry) string {
	if e.lead != 0 {
		return "(" + rule.LeadText(e.lead) + ")" + e.form
	}
	return e.form
}
