//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestMateAt — the place of the nearest open quotation mark of another shape of a sign's own mark: “ or ″ for ", ' or ′ for ’, the nearest of them when more than one stands open; -1 when only a mark of its own kind, a mark of the other kind (a single one for a double one) or a bracket stands open, when nothing does, and for a sign that is no quotation mark
package parse

import "testing"

func TestMateAt(t *testing.T) {
	for _, c := range []struct {
		way  string
		sign rune
		want int
	}{
		{"“", '"', 0},
		{"(“[", '"', 1},
		{"″", '”', 0},
		{"\"(“", '”', 0},
		{"“″", '"', 1},
		{"'", '’', 0},
		{"‘", '′', 0},
		{"\"", '"', -1},
		{"“", '”', -1},
		{"'", '"', -1},
		{"‘", '”', -1},
		{"(", '"', -1},
		{"", '"', -1},
		{"“", ')', -1},
		{"(", ')', -1},
	} {
		if got := mateAt([]rune(c.way), pairRows[c.sign]); got != c.want {
			t.Errorf("%c with %q open: %d, want %d", c.sign, c.way, got, c.want)
		}
	}
}
