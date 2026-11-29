//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestSlotKept — the closing curly bracket right after the letters read is kept when it closes one name whose opening bracket stands right after a slash among those letters; not another sign, a bracket with no partner, one whose opening bracket has no slash before it, nor one whose opening bracket stands before the letters read
package parse

import "testing"

func TestSlotKept(t *testing.T) {
	for _, c := range []struct {
		text     string
		from, to int
		want     int
	}{
		{"/a/{id}", 0, 6, 7},
		{"/a/{id}.", 0, 6, 7},
		{"/a/b.", 0, 4, 4},
		{"/a/id}", 0, 5, 5},
		{"a{id}", 0, 4, 4},
		{"/{id}", 2, 4, 4},
	} {
		if got := slotKept([]rune(c.text), c.from, c.to); got != c.want {
			t.Errorf("%q: %d, want %d", c.text, got, c.want)
		}
	}
}
