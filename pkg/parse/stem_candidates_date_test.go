//ff:func feature=parse type=reader control=sequence
//ff:what TestStemCandidatesDate — the letters of a date written with full stops, its last full stop with them, are the date under the tail that names them (dateStopTails), with or without a piece; under a tail of no piece that names no stem they are read in no way (the date is read by its own tail, and no new word of the same letters stands beside it), and under a tail with a piece that names no stem they are the new word as before
package parse

import "testing"

func TestStemCandidatesDate(t *testing.T) {
	sc := scanOf("2005.3.1.부터")
	named := sc.dateStopTails(9)[0]
	if got := sc.stemCandidates(0, named, false, false); len(got) != 1 || got[0].name != dateName || got[0].stem != "2005.3.1." || got[0].v != 1 {
		t.Fatal(got)
	}
	chained := joined(sc.dateStopTails(9), piece{text: "부터", names: "보조사:부터", verdict: 1})[0]
	if got := sc.stemCandidates(0, chained, true, false); len(got) != 1 || got[0].name != dateName {
		t.Fatal("with a particle", got)
	}
	if got := sc.stemCandidates(0, tail{start: 9}, false, false); got != nil {
		t.Fatal("no piece and no name", got)
	}
	plain := tail{start: 9, pieces: []piece{{text: "부터", names: "보조사:부터", verdict: 1}}}
	if got := sc.stemCandidates(0, plain, true, false); len(got) == 0 || got[len(got)-1].name != "" || got[0].name == dateName {
		t.Fatal("a piece and no name: the new word as before", got)
	}
}
