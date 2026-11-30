//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestSameConsonants — one consonant letter written two or more times (ㅂㅂ, ㅂㅂㅂ); not one letter alone, a run of different consonant letters, the empty string, nor letters with a syllable or a vowel letter in them
package parse

import "testing"

func TestSameConsonants(t *testing.T) {
	for _, s := range []string{"ㅂㅂ", "ㅂㅂㅂ", "ㅎㅎㅎㅎ"} {
		if !sameConsonants(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"", "ㅂ", "ㅂㅈ", "ㅂㅂㅈ", "뚜뚜", "ㅏㅏ", "ㅂㅂ뚜", "bb"} {
		if sameConsonants(s) {
			t.Fatal(s)
		}
	}
}
