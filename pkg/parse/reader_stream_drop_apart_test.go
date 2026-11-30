//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamDropApart — end to end with the word table of testdata, a unit that is a quoting closing alone (라는, 라, 라며, 라면서, 라니) is read as the copula's dropped stem and the closing attached to the unit before (+(이)+라는); another closing alone is not read so (다, 면, 고), and nothing is read so without a word table
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamDropApart(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	bare, _ := New(Options{})
	for in, want := range map[string]string{
		"foo 라는 사과": "+(이)[ko:서술격:이(빠짐)]+라는[ko:꾸밈:라는]",
		"사과 라 하나":   "+(이)[ko:서술격:이(빠짐)]+라[ko:맺음:라]",
		"사과 라며 먹다":  "+(이)[ko:서술격:이(빠짐)]+라며[ko:맺음:라며]",
		"사과 라면서 먹다": "+(이)[ko:서술격:이(빠짐)]+라면서[ko:맺음:라면서]",
		"사과 라니":     "+(이)[ko:서술격:이(빠짐)]+라니[ko:맺음:라니]",
	} {
		if got := streamText(r, in); !strings.Contains(got, "\n"+want+"\n") {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
		if got := streamText(bare, in); strings.Contains(got, "+(이)[ko:서술격:이(빠짐)]+라") {
			t.Errorf("%s without a word table\n%s", in, got)
		}
	}
	for _, in := range []string{"사과 다 먹다", "사과 면 먹다", "사과 고 먹다"} {
		if got := streamText(r, in); strings.Contains(got, "\n+(이)[ko:서술격:이(빠짐)]") {
			t.Errorf("%s: a dropped stem at the head of a unit\n%s", in, got)
		}
	}
}
