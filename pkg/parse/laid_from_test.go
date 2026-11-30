//ff:func feature=parse type=helper control=sequence
//ff:what TestLaidFrom — the stretches of one unit laid at their places: the first at the place given and glued as told, each next right after the letters of the one before and glued; what a window kept is dropped; none for no stretch
package parse

import "testing"

func TestLaidFrom(t *testing.T) {
	in := []unitStretch{{contest: Contest{Text: "`"}}, {contest: Contest{Text: "곰솜"}, redo: &redo{}}, {contest: Contest{Text: "."}}}
	got := laidFrom(in, 4, false)
	if len(got) != 3 || got[0].at != 4 || got[0].glued || got[1].at != 5 || !got[1].glued || got[1].st.redo != nil || got[2].at != 7 || !got[2].glued {
		t.Fatal(got)
	}
	if in[1].redo == nil {
		t.Fatal("the stretches given are not changed")
	}
	if first := laidFrom(in[:1], 0, true); !first[0].glued {
		t.Fatal("the first is glued when told")
	}
	if got := laidFrom(nil, 3, true); len(got) != 0 {
		t.Fatal(got)
	}
}
