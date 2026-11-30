//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamDropEo — end to end with the word table of testdata, the closing 어 written right after a nominal of the table that ends in a vowel is read after the copula's dropped stem (사과어, 문제어요), lowered by the rebuttal of dropAdn (its verdict is below a half); not after a word no table has (뚜루어), and not without a word table
package parse

import (
	"strings"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestReaderStreamDropEo(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	bare, _ := New(Options{})
	for in, want := range map[string]string{
		"사과어":  "사과[ko:열쇠:체언]+(이)[ko:서술격:이(빠짐)]+어[ko:맺음:어]",
		"문제어요": "문제[ko:열쇠:체언]+(이)[ko:서술격:이(빠짐)]+어[ko:맺음:어]+요[ko:보조사:요]",
	} {
		if got := streamText(r, in); !strings.Contains(got, "\n"+want+"\n") {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
		if got := streamText(bare, in); strings.Contains(got, "(이)[ko:서술격:이(빠짐)]+어") {
			t.Errorf("%s without a word table\n%s", in, got)
		}
	}
	if got := streamText(r, "뚜루어"); strings.Contains(got, "(이)[ko:서술격:이(빠짐)]+어") {
		t.Errorf("after a word no table has\n%s", got)
	}
	sc := wordsScan("사과어", layerCost)
	eo := rule.Piece{Form: "이", HasStem: true, Prev: '과', After: droppedEo, Next: rule.SlotClosing, Right: rule.RightDone}
	if v := sc.judge(sc.ix.dropped, 2, 2, eo); v <= 0 || v >= 0.5 {
		t.Error("the stem dropped before 어 is lowered", v)
	}
}
