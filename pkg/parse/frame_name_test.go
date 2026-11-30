//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestFrameName — the head of a pair's unit read as its letter alone keeps the kind it falls into by default when the table of pairs reads the sign only at the two ends of a word (│: 기호:상자 그림); a sign of a pair read anywhere has no name so (a bracket, a quotation mark, a backtick), and neither has a letter no table of special letters names
package parse

import "testing"

func TestFrameName(t *testing.T) {
	for sign, want := range map[rune]Name{
		'│':  {Kind: "기호", Form: "상자 그림"},
		'(':  {},
		'\'': {},
		'<':  {},
		'`':  {},
		'가':  {},
	} {
		if got := frameName(sign); got != want {
			t.Errorf("frameName(%c) = %+v, want %+v", sign, got, want)
		}
	}
}
