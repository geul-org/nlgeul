//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what twiceRun — are letters a run of two or more Hangul syllables written twice with nothing else (휘뚱휘뚱, 우당탕우당탕); one syllable written twice (깡깡) and letters that are not all Hangul syllables are not
package parse

func twiceRun(text string) bool {
	s := []rune(text)
	half := len(s) / 2
	if half < 2 || len(s)%2 != 0 {
		return false
	}
	for i := range half {
		if s[i] != s[half+i] || s[i] < '가' || s[i] > '힣' {
			return false
		}
	}
	return true
}
