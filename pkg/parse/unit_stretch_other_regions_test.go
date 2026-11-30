//ff:func feature=parse type=helper control=sequence
//ff:what TestUnitStretchOtherRegions — the regions of the other reading of a stretch, one for each of its stretches at the place of the sentence it is laid at, with the unit of the stretch's contest; the first is glued as the stretch is, the others as they were laid; none for a stretch with no other reading
package parse

import "testing"

func TestUnitStretchOtherRegions(t *testing.T) {
	word := func(text string) unitStretch {
		br := Branch{Words: []Eojeol{{Parts: []Part{{Text: text, Stem: true}}, End: len([]rune(text))}}, Verdict: 1, Pref: -1}
		return unitStretch{contest: Contest{Text: text, Branches: []Branch{br}}}
	}
	st := unitStretch{contest: Contest{Text: "`가 나`"}, others: []otherStretch{{word("`"), 0, true}, {word("가"), 1, true}, {word("나"), 3, false}, {word("`"), 4, true}}}
	got := st.otherRegions(Contest{Unit: 7, Glued: false, Text: "`가 나`"}, 10)
	if len(got) != 4 || got[0].span != (Span{10, 11}) || got[1].span != (Span{11, 12}) || got[2].span != (Span{13, 14}) || got[3].span != (Span{14, 15}) {
		t.Fatal(got)
	}
	first, second, third := got[0].nodes[0].Contest, got[1].nodes[0].Contest, got[2].nodes[0].Contest
	if first.Unit != 7 || first.Glued || !second.Glued || second.Unit != 7 || third.Glued {
		t.Fatal(first, second, third)
	}
	if glued := st.otherRegions(Contest{Glued: true, Text: "`가 나`"}, 0); !glued[0].nodes[0].Contest.Glued {
		t.Fatal("the first is glued as the stretch is")
	}
	if none := (unitStretch{}).otherRegions(Contest{}, 0); len(none) != 0 {
		t.Fatal(none)
	}
}
