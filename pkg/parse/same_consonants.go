//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what sameConsonants — are letters one Hangul consonant letter (the compatibility letters ㄱ to ㅎ) written two or more times with nothing else (ㅇㅇㅇ, ㅁㅁ); one such letter alone and a run of different ones (ㅎㅁ) are not
package parse

func sameConsonants(text string) bool {
	s := []rune(text)
	for _, r := range s {
		if r != s[0] {
			return false
		}
	}
	return len(s) >= 2 && consonantRun(text)
}
