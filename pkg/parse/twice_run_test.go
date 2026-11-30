//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestTwiceRun — a run of two or more Hangul syllables written twice (뚜루뚜루, 우당탕우당탕); not one syllable written twice, a run of an odd length, two halves that differ, nor letters that are no Hangul syllables
package parse

import "testing"

func TestTwiceRun(t *testing.T) {
	for _, s := range []string{"뚜루뚜루", "우당탕우당탕"} {
		if !twiceRun(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"", "뚜", "뚜뚜", "뚜루뚜", "뚜루뚜라", "뚜루루뚜", "abab", "뚜a뚜a", "ㅂㅂㅂㅂ", "뚜루뚜루뚜루뚜"} {
		if twiceRun(s) {
			t.Fatal(s)
		}
	}
}
