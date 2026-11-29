//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestPointed — a number written with a point is told by the name 수:십진 and the point in its letters; a run of digits, a date written with points and a new word with a point are none
package parse

import "testing"

func TestPointed(t *testing.T) {
	for _, c := range []struct {
		name, text string
		want       bool
	}{
		{decimalName, "3.5", true},
		{decimalName, "1,000.5", true},
		{decimalName, "35", false},
		{decimalName, "1,000", false},
		{numName + ":날짜", "5.18", false},
		{"열:버전", "3.5", false},
		{numName, "3.5", false},
		{"", "3.5", false},
	} {
		if got := pointed(c.name, c.text); got != c.want {
			t.Errorf("pointed(%q, %q) = %v, want %v", c.name, c.text, got, c.want)
		}
	}
}
