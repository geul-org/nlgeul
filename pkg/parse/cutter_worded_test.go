//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestCutterWorded — a span of code cut as words between two backticks that open and close: the opening backtick alone, the words between at their spaces, the closing backtick with what is written onto it; the depth is one more than what stands open before the span, a pair between the backticks is one deeper still, a sign that ends a word stays in its unit, none when nothing but spaces stands between the backticks or the pair touches another backtick, and the cutter of the sentence is left as it was (its ways of standing open, its spans of code)
package parse

import (
	"reflect"
	"testing"
)

func TestCutterWorded(t *testing.T) {
	ix, _ := newIndex(Options{})
	for _, c := range []struct {
		text string
		at   int
		open []string
		want []string
		head []pairing
		tail []pairing
	}{
		{"`곰 솜`을 본다", 0, []string{""}, []string{"`", "곰", "솜", "`을"}, []pairing{{openName, 1, 1}}, []pairing{{shutName, 1, 1}}},
		{"곰(`솜`이)", 2, []string{"("}, []string{"`", "솜", "`이"}, []pairing{{openName, 2, 1}}, []pairing{{shutName, 2, 1}}},
		{"`곰 (솜) 봄.`", 0, []string{""}, []string{"`", "곰", "(", "솜", ")", "봄.", "`"}, []pairing{{openName, 1, 1}}, []pairing{{shutName, 1, 1}}},
		{"`a b`", 0, []string{""}, []string{"`", "a", "b", "`"}, []pairing{{openName, 1, 1}}, []pairing{{shutName, 1, 1}}},
	} {
		cut := newCutter(ix, c.text, false)
		cut.open = c.open
		j := cut.code[c.at]
		got := cut.worded(c.at, j, cut.ontoEnd(j+1))
		var texts []string
		for _, u := range got {
			texts = append(texts, u.text)
		}
		if !reflect.DeepEqual(texts, c.want) {
			t.Errorf("%q: units %q, want %q", c.text, texts, c.want)
			continue
		}
		first, last := got[0], got[len(got)-1]
		if first.name != pairName || first.head != 1 || first.bare || !reflect.DeepEqual(first.candidates, c.head) {
			t.Errorf("%q: the opening backtick %+v", c.text, first)
		}
		if last.name != pairName || last.head != 1 || last.bare || !reflect.DeepEqual(last.candidates, c.tail) {
			t.Errorf("%q: the closing backtick %+v", c.text, last)
		}
		if !reflect.DeepEqual(cut.open, c.open) || cut.code[c.at] != j || !cut.inside[c.at] || cut.ticks != nil {
			t.Errorf("%q: the cutter was moved: open %q", c.text, cut.open)
		}
	}
	for _, text := range []string{"``", "```go", "` `"} {
		empty := newCutter(ix, text, false)
		if got := empty.worded(0, empty.code[0], len(empty.r)); got != nil {
			t.Errorf("%q: nothing stands between the backticks, yet %+v", text, got)
		}
	}
	fence := newCutter(ix, "곰 ``` 솜 ```", false)
	if got := fence.worded(4, fence.code[4], len(fence.r)-2); got != nil || fence.code[4] != 8 {
		t.Fatal("a pair that touches another backtick", got)
	}
	if got := newCutter(ix, "``곰` 솜", false).worded(1, 3, 4); got != nil {
		t.Fatal("a backtick right before the opening one", got)
	}
	cut := newCutter(ix, "`곰 (솜) 봄`", false)
	got := cut.worded(0, cut.code[0], len(cut.r))
	if in := got[2]; in.text != "(" || !reflect.DeepEqual(in.candidates, []pairing{{openName, 2, 1}}) {
		t.Fatal("a bracket between the backticks is one deeper", in)
	}
}
