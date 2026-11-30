//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestSignShapesSlash — numbers joined by a slash in the shape of a date (1/12, 3/20) are read first as a fraction, sent up as the two numbers and the slash between them (fractionWord), by the order of the shapes of the slash (signShapes: the fraction before 날짜), with the date of the same letters right behind it, of the same verdict and preference, with the rules of a sentence or without them; numbers that no date fits (34/1000) are a fraction alone; a particle or a unit after the fraction follows the second number, and letters a slash joins that are no two numbers and one slash (1/3~4) have no fraction among their candidates
package parse

import (
	"strings"
	"testing"
)

func TestSignShapesSlash(t *testing.T) {
	r := streamReader(t, "words-stream.tsv")
	for _, c := range []struct {
		text  string
		ruled bool
	}{{"1/12", true}, {"1/12", false}, {"3/20", true}, {"3/20", false}} {
		month, day, _ := strings.Cut(c.text, "/")
		part, date := month+"[:수:십진]+/[:기호:빗금]+"+day+"[:수:십진]", c.text+"[:수:날짜]"
		st := r.Stream(c.text)
		if !c.ruled {
			st.rules = nil
		}
		seg, _ := st.Next()
		now := seg.Nodes[0]
		if now.Contest.Branches[0].String() != part || now.Contest.Branches[1].String() != date {
			t.Fatalf("%s (rules %v): fraction first, date right behind: %q", c.text, c.ruled, now.Contest.Branches)
		}
		p, _ := branchNamed(now, part)
		d, _ := branchNamed(now, date)
		if p.Pref != d.Pref || p.Verdict != d.Verdict {
			t.Fatalf("%s: the same preference and verdict: %v %v", c.text, p, d)
		}
	}
	seg, _ := r.Stream("34/1000").Next()
	if got := seg.Nodes[0].Contest.Branches; len(got) != 1 || got[0].String() != "34[:수:십진]+/[:기호:빗금]+1000[:수:십진]" {
		t.Fatal("no date: a fraction", got)
	}
	for text, want := range map[string]string{
		"1/12에":    "1[:수:십진]+/[:기호:빗금]+12[:수:십진]+에[ko:부사격:에]",
		"5/12%":    "5[:수:십진]+/[:기호:빗금]+12[:수:십진]+%[ko:단위:퍼센트]",
		"34/1,000": "34[:수:십진]+/[:기호:빗금]+1,000[:수:십진]",
		"1.5/100":  "1.5[:수:십진]+/[:기호:빗금]+100[:수:십진]",
	} {
		seg, _ := r.Stream(text).Next()
		if _, at := branchNamed(seg.Nodes[0], want); at < 0 {
			t.Errorf("%s: %q", text, seg.Nodes[0].Contest.Branches)
		}
	}
	seg, _ = r.Stream("1/3~4").Next()
	for _, br := range seg.Nodes[0].Contest.Branches {
		if strings.Contains(br.String(), "빗금") || strings.Contains(br.String(), fractionKind) {
			t.Fatal("no fraction on other letters", br.String())
		}
	}
}
