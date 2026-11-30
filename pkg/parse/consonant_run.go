//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what consonantRun — are letters a run of Hangul consonant letters alone (the compatibility letters ㄱ to ㅎ: ㅇㅇㅇ, ㄱ, ㅎㅁ); the empty string is not
package parse

func consonantRun(text string) bool {
	for _, r := range text {
		if r < 'ㄱ' || r > 'ㅎ' {
			return false
		}
	}
	return text != ""
}
