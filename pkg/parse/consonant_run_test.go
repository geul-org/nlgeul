//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestConsonantRun — a run of Hangul consonant letters alone (ㅂㅂㅂ, ㄱ, ㅎ); not the empty string, a syllable, a vowel letter, nor a run with any of them in it
package parse

import "testing"

func TestConsonantRun(t *testing.T) {
	for _, s := range []string{"ㅂㅂㅂ", "ㄱ", "ㅎ", "ㄱㅎ"} {
		if !consonantRun(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"", "가", "ㅏ", "ㅂ가", "가ㅂ", "ㅂㅏ", "b", "ㅂ ㅂ"} {
		if consonantRun(s) {
			t.Fatal(s)
		}
	}
}
