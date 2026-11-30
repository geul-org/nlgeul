//ff:func feature=parse type=reader control=sequence
//ff:what TestKeptAt — the candidates before a sign between letters are those kept there with the words of no markers that end there (a new word stands though no change of script shows its end), worked out once for a place; at the unit's first place they are the candidates the unit begins from, as they are
package parse

import "testing"

func TestKeptAt(t *testing.T) {
	sc := scanOf("구름·돌")
	best := [][]*path{{{verdict: 1}}, nil, nil, nil, nil}
	got := sc.keptAt(best, 2)
	if len(got) != 1 || got[0].sig != "구름[ko:추정:체언]" {
		t.Fatal(got)
	}
	if first := sc.keptAt(best, 0); len(first) != 1 || first[0] != best[0][0] {
		t.Fatal("at the first place: the candidates the unit begins from", first)
	}
	if again := sc.keptAt(nil, 2); len(again) != 1 || again[0] != got[0] {
		t.Fatal("worked out once", again)
	}
}
