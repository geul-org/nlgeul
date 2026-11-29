//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestFindMidAsk — a question mark and an exclamation mark between letters are found as signs read as words of their own, named as at a unit's edge (물음표, 느낌표), next to another sign too; one hyphen between two Hangul syllables is found as a dash (줄표), not with a Latin letter or a digit on a side; the full stop kept at a unit's end with the initials before it is found as 마침표, a full stop after other letters is not
package parse

import "testing"

func TestFindMidAsk(t *testing.T) {
	for text, kind := range map[string]string{"왔나?그래": "기호:물음표", "좋다!그래": "기호:느낌표", "그는-나는": "기호:줄표"} {
		got := scanOf(text)
		if len(got.mid) != 1 || len(got.mid[2].candidates) != 1 || got.mid[2].candidates[0].Name != nameOf(kind) || got.mid[2].candidates[0].Stem {
			t.Errorf("%q: %v, want %s", text, got.mid, kind)
		}
	}
	if got := scanOf("구름?…돌"); len(got.mid) != 1 || got.mid[2].candidates[0].Name != nameOf("기호:물음표") {
		t.Fatal("next to another sign", got.mid)
	}
	for _, text := range []string{"곰-x", "x-곰", "곰-3", "곰?", "곰.돌"} {
		if got := scanOf(text); len(got.mid) != 0 {
			t.Errorf("%q: %v", text, got.mid)
		}
	}
	end := scanOf("X.Y.")
	if len(end.mid) != 1 || len(end.mid[3].candidates) != 1 || end.mid[3].candidates[0].Text != "." || end.mid[3].candidates[0].Name != nameOf(stopName) {
		t.Fatal("the full stop kept with initials", end.mid)
	}
	if got := scanOf("X.Y.는"); len(got.mid) != 0 {
		t.Fatal("not at the unit's end", got.mid)
	}
}
