//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestTickWay — one reading of a backtick read as a sign of a pair: an opening one deeper than the signs that stand open, the backtick put after them; a closing as deep as the open backtick's place in the way, the way cut back to before it; a closing at depth 0 with the way as it was when no backtick stands open
package parse

import "testing"

func TestTickWay(t *testing.T) {
	for _, c := range []struct {
		name  string
		stack string
		at    int
		want  pairWay
	}{
		{openName, "", -1, pairWay{pairing{openName, 1, 1}, "`"}},
		{openName, "(\"", -1, pairWay{pairing{openName, 3, 1}, "(\"`"}},
		{shutName, "(`[", 1, pairWay{pairing{shutName, 2, 1}, "("}},
		{shutName, "`", 0, pairWay{pairing{shutName, 1, 1}, ""}},
		{shutName, "(", -1, pairWay{pairing{shutName, 0, 1}, "("}},
	} {
		if got := tickWay(c.name, []rune(c.stack), c.at, '`'); got != c.want {
			t.Errorf("%s in %q at %d: %+v, want %+v", c.name, c.stack, c.at, got, c.want)
		}
	}
}
