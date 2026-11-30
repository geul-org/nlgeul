//ff:func feature=parse type=helper control=sequence
//ff:what bigPart — is a part a greater number written after a number (만 of 7만, 억 of 3억): one letter of sinoBigs named as a greater number after digits is (bigName); a number of more letters with that name (삼십 of 이삼십) is none
package parse

import "strings"

func bigPart(p Part) bool {
	return p.Name.kindForm() == bigName && len([]rune(p.Text)) == 1 && strings.Contains(sinoBigs, p.Text)
}
