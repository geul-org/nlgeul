//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestCutterNext — the unit at a place by what stands there: plain letters up to the next sign of a pair, an opening sign alone (the ways of standing open move past it), a span of code with what is written onto it and with the units it makes read as words between two backticks that open and close (others; the ways of standing open are not moved past it), a closing sign with the particle written onto it (the ways move back), a sign read as nothing but a letter in its word, a sign that is also its letter, a sign that cuts the sentence (a plus between letters) alone; the first unit of an input line, a space right after a unit and the facts of its place in its line (a space on both sides of it) are told, and whether a unit of letters stands alone in a round bracket written onto a word (III of 크로뮴(III), not after a space)
package parse

import (
	"reflect"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestCutterNext(t *testing.T) {
	ix, _ := newIndex(Options{})
	c := newCutter(ix, "곰(`a`를)이\n'가' x < y", false)
	force := forceQuoteSide
	low := 2/(1+force) - 1
	steps := []struct {
		at   int
		want unit
		end  int
		open []string
	}{
		{0, unit{text: "곰", first: true}, 1, []string{""}},
		{1, unit{text: "(", head: 1, name: pairName, candidates: []pairing{{openName, 1, 1}}}, 2, []string{"("}},
		{2, unit{text: "`a`를", head: 3, name: codeName, others: []unit{{text: "`", head: 1, name: pairName, candidates: []pairing{{openName, 2, 1}}}, {text: "a"}, {text: "`를", head: 1, name: pairName, candidates: []pairing{{shutName, 2, 1}}}}}, 6, []string{"("}},
		{6, unit{text: ")이", head: 1, name: pairName, candidates: []pairing{{shutName, 1, 1}}, spaced: true}, 8, []string{""}},
		{9, unit{text: "'", head: 1, name: pairName, candidates: []pairing{{openName, 1, 1}}, bare: true, first: true}, 10, []string{"'", ""}},
		{10, unit{text: "가", spaced: false}, 11, []string{"'", ""}},
		{11, unit{text: "'", head: 1, name: pairName, candidates: []pairing{{shutName, 1, 1}, {openName, 1, low}}, bare: true, spaced: true}, 12, []string{"", "'"}},
		{13, unit{text: "x", spaced: true, facts: rule.MarkApart}, 14, []string{"", "'"}},
		{15, unit{text: "<", spaced: true, facts: rule.MarkApart}, 16, []string{"", "'"}},
	}
	for _, s := range steps {
		got, end := c.next(s.at)
		if !reflect.DeepEqual(got, s.want) || end != s.end || !reflect.DeepEqual(c.open, s.open) {
			t.Errorf("next(%d): %+v end %d open %q\nwant %+v end %d open %q", s.at, got, end, c.open, s.want, s.end, s.open)
		}
	}
	if in, _ := newCutter(ix, "크로뮴(III)", false).next(4); in.text != "III" || !in.bracketed {
		t.Fatal("letters alone in a round bracket written onto a word", in)
	}
	if in, _ := newCutter(ix, "크로뮴 (III)", false).next(5); in.text != "III" || in.bracketed {
		t.Fatal("a bracket written apart", in)
	}
	plus, end := newCutter(ix, "곰+돌", false).next(1)
	if plus.text != "+" || plus.head != 0 || plus.name != "" || plus.candidates != nil || end != 2 {
		t.Fatal("a sign that cuts the sentence is a unit alone", plus, end)
	}
}
