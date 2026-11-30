//ff:func feature=parse type=reader control=sequence
//ff:what TestReaderStreamTypoNone — with no word table and the misses table (missesFile) a closing written wrong is read as the right closing's candidate with the letters it is written with added (할께 as 할게's 하+(ㄹ)게 candidate, the stem as the table-less candidate gives it); no noun is read as written wrong, and no candidate of a form written right has a mark; with no misses table either nothing is read as written wrong
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamTypoNone(t *testing.T) {
	r, err := New(Options{Misses: missesFile})
	if err != nil {
		t.Fatal(err)
	}
	none, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := streamText(none, "할께"); strings.Contains(got, "오타정정") || !strings.Contains(got, "\n할께[ko:추정:체언]\n") {
		t.Fatal("no misses table", got)
	}
	got := streamText(r, "할께")
	if want := "\n하[ko:추정:용언]+(ㄹ)게[ko:맺음:ㄹ게,오타정정:ㄹ께]\n"; !strings.Contains(got, want) {
		t.Fatalf("missing %q in\n%s", want, got)
	}
	if right := streamText(r, "할게"); !strings.Contains(right, "\n하[ko:추정:용언]+(ㄹ)게[ko:맺음:ㄹ게]\n") || strings.Contains(right, "오타정정") {
		t.Fatal(right)
	}
	if got := streamText(r, "역활"); strings.Contains(got, "오타정정") {
		t.Fatal(got)
	}
	if got := streamText(r, "갈려고"); !strings.Contains(got, "\n가[ko:추정:용언]+려고[ko:맺음:려고,오타정정:ㄹ려고]\n") || !strings.Contains(got, "\n갈[ko:추정:용언]+려고[ko:맺음:려고]\n") {
		t.Fatal(got)
	}
}
