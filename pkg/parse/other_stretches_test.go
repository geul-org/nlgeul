//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestOtherStretches — the other reading of a span of code as stretches laid at their places in the span's letters, the spaces between the words counted: the opening backtick, each word (glued when no space stands before it), the closing backtick and what is written onto it, up to the place given; the sign after the letters is left out, and nothing is given when no stretch ends at the place
package parse

import (
	"reflect"
	"testing"
)

func TestOtherStretches(t *testing.T) {
	ix, _ := newIndex(Options{})
	u := unitsOf(ix, "`곰 솜`을.", false)[0]
	if u.name != codeName || len(u.others) != 4 {
		t.Fatal(u)
	}
	got := otherStretches(ix, u, 6, &netStats{})
	var texts []string
	var ats []int
	var glued []bool
	for _, o := range got {
		texts, ats, glued = append(texts, o.st.contest.Text), append(ats, o.at), append(glued, o.glued)
	}
	if !reflect.DeepEqual(texts, []string{"`", "곰", "솜", "`", "을"}) || !reflect.DeepEqual(ats, []int{0, 1, 3, 4, 5}) || !reflect.DeepEqual(glued, []bool{true, true, false, true, true}) {
		t.Fatal(texts, ats, glued)
	}
	if otherStretches(ix, u, 2, &netStats{}) == nil || otherStretches(ix, u, 3, &netStats{}) != nil || otherStretches(ix, u, 20, &netStats{}) != nil {
		t.Fatal("only up to a place a stretch ends at")
	}
}
