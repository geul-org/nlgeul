//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestInitialsStream — end to end, with no word table: initials written with full stops are read whole as a run of Latin letters with their last full stop, at a unit's end (the reading that takes the full stop off as a sentence's stays), before a comma and with a particle written onto them, and ones longer than a new word's stem too; one letter and a full stop, and a word of several letters and a full stop, are read as they were; a question mark between letters is a word of its own, and the ellipsis after it closes it; the hyphen cut out between two amounts is its letters and then the hyphen that joins them
package parse

import "testing"

func TestInitialsStream(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"그는 X.Y. 간다", []string{"X.Y.[:열:영숫자]", "X.Y[ko:추정:체언] .[:기호:마침표]"}},
		{"X.Y., 그리고", []string{"X.Y.[:열:영숫자]", ",[:기호:쉼표]"}},
		{"X.Y.는 크다", []string{"X.Y.[:열:영숫자]+는[ko:보조사:는]"}},
		{"A.B.C.D.E.F.G.는 크다", []string{"A.B.C.D.E.F.G.[:열:영숫자]+는[ko:보조사:는]"}},
		{"X. 그리고", []string{"X[:열:영숫자]", ".[:기호:마침표]"}},
		{"XY. 그리고", []string{"XY[:열:영숫자]", ".[:기호:마침표]"}},
		{"왔나?그래", []string{"왔나[ko:추정:체언] ?[:기호:물음표] 그래[ko:추정:체언]"}},
		{"구름?…돌", []string{"구름[ko:추정:체언] ?[:기호:물음표]+…[:기호:줄임표] 돌[ko:추정:체언]"}},
		{"3년-5년", []string{"3[:수:십진]+년[ko:단위:년]", "-", "-[:붙임:-]", "5[:수:십진]+년[ko:단위:년]"}},
	} {
		if lines := streamLines(r, c.in); !linesInOrder(lines, c.want) {
			t.Errorf("%q: %q, want in this order %q", c.in, lines, c.want)
		}
	}
}
