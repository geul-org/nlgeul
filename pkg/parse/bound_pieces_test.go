//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestBoundPieces — a name bound by hyphens is cut into its pieces: runs of Latin letters and digits, the asterisk of a glob alone or at a run's head; one piece, an empty piece, a piece with another letter or an asterisk inside it, and pieces that are all digits give none
package parse

import (
	"slices"
	"testing"
)

func TestBoundPieces(t *testing.T) {
	if got := boundPieces("h-Cat"); !slices.Equal(got, []string{"h", "Cat"}) {
		t.Fatal(got)
	}
	if got := boundPieces("*-LENGTH-*WORD"); !slices.Equal(got, []string{"*", "LENGTH", "*WORD"}) {
		t.Fatal("the asterisks of a glob", got)
	}
	if got := boundPieces("F-35"); !slices.Equal(got, []string{"F", "35"}) {
		t.Fatal("a run of digits beside a run of letters", got)
	}
	for _, stem := range []string{"Cat", "a--b", "-a", "a-", "a-가", "a*b-c", "10-20", "2005-03-01"} {
		if got := boundPieces(stem); got != nil {
			t.Fatal(stem, got)
		}
	}
}
