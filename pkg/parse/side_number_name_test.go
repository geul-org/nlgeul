//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestSideNumberName — a number of a fraction is named as it is where it stands alone: digits (with commas or a point) 수:십진, with a sign at its front as the table of number heads names the sign (부호:음, 부호:양, 돈:달러), with the prefix 제 차례:십진
package parse

import "testing"

func TestSideNumberName(t *testing.T) {
	for text, want := range map[string]Name{
		"3": {"수", "십진"}, "1,000": {"수", "십진"}, "1.5": {"수", "십진"},
		"-1": {"부호", "음"}, "+1": {"부호", "양"}, "$1": {"돈", "달러"}, "제1": {"차례", "십진"},
	} {
		if got := sideNumberName(text); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
}
