//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what leadOf — a form as a table writes it, read into its lead and its syllables (ㄴ다: 다 under ㄴ, 어/아서: 서 after 어/아/여, 면: whole syllables); false when what follows the lead is not all Hangul syllables
package parse

import "strings"

func leadOf(s string) (int, string, bool) {
	lead, form := leadNone, s
	for name, v := range leadNames {
		if strings.HasPrefix(form, name) {
			lead, form = v, strings.TrimPrefix(form, name)
		}
	}
	for _, r := range form {
		if r < '가' || r > '힣' {
			return 0, "", false
		}
	}
	return lead, form, true
}
