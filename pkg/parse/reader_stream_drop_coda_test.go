//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamDropCoda — end to end with the word table of testdata, 야 written right after a nominal of the table that ends in a final consonant is read as the closing after the copula's dropped stem (마당야, 입력야); not after a word no table has (뚜룩야), not before another closing (마당다), and not without a word table
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamDropCoda(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	bare, _ := New(Options{})
	for in, want := range map[string]string{
		"마당야": "마당[ko:열쇠:체언]+(이)[ko:서술격:이(빠짐)]+야[ko:맺음:야]",
		"입력야": "입력[ko:열쇠:체언]+(이)[ko:서술격:이(빠짐)]+야[ko:맺음:야]",
	} {
		if got := streamText(r, in); !strings.Contains(got, "\n"+want+"\n") {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
		if got := streamText(bare, in); strings.Contains(got, "(이)[ko:서술격:이(빠짐)]+야") {
			t.Errorf("%s without a word table\n%s", in, got)
		}
	}
	for _, in := range []string{"뚜룩야", "마당다"} {
		if got := streamText(r, in); strings.Contains(got, "+(이)[ko:서술격:이(빠짐)]+야") || strings.Contains(got, "마당[ko:열쇠:체언]+(이)[ko:서술격:이(빠짐)]") {
			t.Errorf("%s: a stem dropped after a final consonant\n%s", in, got)
		}
	}
}
