//ff:func feature=parse type=helper control=sequence
//ff:what hiddenTitle — are letters one Hangul consonant letter with the title 씨 written right onto it and nothing else (ㄱ씨: a person named by a consonant letter); a consonant letter with any other word after it, two consonant letters before 씨 and 씨 alone are not
package parse

func hiddenTitle(text string) bool {
	s := []rune(text)
	return len(s) == 2 && consonantRun(string(s[0])) && s[1] == hideTitle
}
