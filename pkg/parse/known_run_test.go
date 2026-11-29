//ff:func feature=parse type=reader control=sequence
//ff:what TestKnownRun — a stem that is exactly one run of Latin letters and digits is read as the run with the run's verdict, or with the best verdict of the table's readings given when that is lower; a stem of Hangul, a part of a run and an atom with a name of its own (a file name, a number) are not
package parse

import "testing"

func TestKnownRun(t *testing.T) {
	sc := wordsScan("foo다", layerCost)
	high := []stemCandidate{{kindCandidate{kindNominal, "", 0.25}, "foo", ""}, {kindCandidate{kindNominal, "", 1}, "foo", ""}}
	if got := sc.knownRun(0, 3, high); len(got) != 1 || got[0].name != runName || got[0].v != sc.ix.run || got[0].kind != 0 {
		t.Fatal(got)
	}
	if got := sc.knownRun(0, 3, high[:1]); len(got) != 1 || got[0].v != 0.25 {
		t.Fatal("not above the table's reading", got)
	}
	if got := sc.knownRun(0, 2, high); got != nil {
		t.Fatal("a part of a run", got)
	}
	if got := sc.knownRun(3, 4, high); got != nil {
		t.Fatal("Hangul", got)
	}
	named := wordsScan("foo.py와 30", layerCost)
	if got := named.knownRun(0, 6, nil); got != nil {
		t.Fatal("a file name", got)
	}
	if got := named.knownRun(8, 10, nil); got != nil {
		t.Fatal("a number", got)
	}
}
