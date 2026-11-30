//ff:func feature=parse type=helper control=sequence
//ff:what TestUpTo — the stretches up to the one that ends at the place given; nil when none ends there (the place falls inside a stretch or after the last) and for no stretch
package parse

import "testing"

func TestUpTo(t *testing.T) {
	in := laidFrom([]unitStretch{{contest: Contest{Text: "`"}}, {contest: Contest{Text: "곰솜"}}, {contest: Contest{Text: "."}}}, 0, false)
	if got := upTo(in, 3); len(got) != 2 || got[1].st.contest.Text != "곰솜" {
		t.Fatal(got)
	}
	if got := upTo(in, 4); len(got) != 3 {
		t.Fatal(got)
	}
	if upTo(in, 2) != nil || upTo(in, 9) != nil || upTo(nil, 0) != nil {
		t.Fatal("no stretch ends there")
	}
}
