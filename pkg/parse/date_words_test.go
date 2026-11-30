//ff:func feature=parse type=reader control=sequence
//ff:what TestDateWords — where a date written with full stops ends with its last full stop, each candidate kept where it begins is grown by the date as a word of no markers (inside a unit and at its end); the candidates given stay in front; nothing is added where no such date ends or where no candidate is kept at its beginning
package parse

import "testing"

func TestDateWords(t *testing.T) {
	sc := scanOf("1.28.은")
	best := make([][]*path, 7)
	best[0] = []*path{{verdict: 1}}
	got := sc.dateWords(nil, best, 5)
	if len(got) != 1 || got[0].sig != "1.28.[:수:날짜]" || got[0].verdict != 1 {
		t.Fatal(got)
	}
	given := &path{sig: "given"}
	if got := sc.dateWords([]*path{given}, best, 5); len(got) != 2 || got[0] != given {
		t.Fatal("the candidates given stay in front", got)
	}
	if got := sc.dateWords(nil, best, 4); got != nil {
		t.Fatal("no date ends there", got)
	}
	if got := sc.dateWords(nil, make([][]*path, 7), 5); got != nil {
		t.Fatal("no candidate kept where it begins", got)
	}
	end := scanOf("2005.3.1.")
	best = make([][]*path, 10)
	best[0] = []*path{{verdict: 1}}
	if got := end.dateWords(nil, best, 9); len(got) != 1 || got[0].sig != "2005.3.1.[:수:날짜]" {
		t.Fatal("at the unit's end", got)
	}
}
