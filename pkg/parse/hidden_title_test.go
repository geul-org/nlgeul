//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestHiddenTitle — one consonant letter with 씨 written onto it (ㅂ씨); not 씨 alone, two consonant letters before 씨, a syllable or a Latin letter before 씨, a consonant letter before any other word, nor letters after 씨
package parse

import "testing"

func TestHiddenTitle(t *testing.T) {
	for _, s := range []string{"ㅂ씨", "ㅎ씨"} {
		if !hiddenTitle(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"", "씨", "ㅂ", "ㅂㅂ씨", "뚜씨", "b씨", "ㅂ군", "ㅂ씨들", "ㅏ씨"} {
		if hiddenTitle(s) {
			t.Fatal(s)
		}
	}
}
