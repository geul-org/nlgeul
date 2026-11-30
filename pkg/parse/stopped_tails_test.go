//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestStoppedTails — each tail that ends where the mark begins, and a word of no markers, closed by each candidate of the mark, all told stopped and none of the tails given changed; no candidate of the mark gives none
package parse

import "testing"

func TestStoppedTails(t *testing.T) {
	lefts := []tail{{start: 1, pieces: []piece{{text: "가", names: "주격:가"}}}}
	stops := []piece{{text: ".", names: stopName, verdict: 1}, {text: ".", names: ellipsisName, verdict: 1}}
	got := stoppedTails(lefts, stops, 2)
	if len(got) != 4 {
		t.Fatal(got)
	}
	for i, x := range got {
		last := x.pieces[len(x.pieces)-1]
		if !x.stopped || last.text != "." || last.names != stops[i/2].names {
			t.Fatal("closed by each candidate, told stopped", i, x)
		}
	}
	if got[0].start != 1 || len(got[0].pieces) != 2 || got[1].start != 2 || len(got[1].pieces) != 1 {
		t.Fatal("the tail before and the word of no markers", got[0], got[1])
	}
	if lefts[0].stopped || len(lefts[0].pieces) != 1 {
		t.Fatal("the tails given are changed", lefts)
	}
	if got := stoppedTails(lefts, nil, 2); len(got) != 0 {
		t.Fatal("no candidate of the mark", got)
	}
}
