//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamDigitSlot — end to end: a slot written right onto a number stands on the copula's dropped stem (3겠다, a number joined by colons 5:3:2겠다, a number with a unit 3개겠다 as before), and no reading puts the slot right on the digit; the unit 시 after a number stays first before the same letter read as a slot (3시다)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamDigitSlot(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		sentence, line string
		first, want    bool
	}{
		{"3겠다", "3[:수:십진]+(이)[ko:서술격:이(빠짐)]+겠[ko:선어말:겠]+다[ko:맺음:다]", true, true},
		{"5:3:2겠다", "5:3:2[:수:비율]+(이)[ko:서술격:이(빠짐)]+겠[ko:선어말:겠]+다[ko:맺음:다]", true, true},
		{"3겠다", "3[:수:십진]+겠[ko:선어말:겠]", false, false},
		{"3개겠다", "3[:수:십진]+개[ko:단위:개]+(이)[ko:서술격:이(빠짐)]+겠[ko:선어말:겠]+다[ko:맺음:다]", true, true},
		{"3시다", "3[:수:십진]+시[ko:단위:시]+(이)[ko:서술격:이(빠짐)]+다[ko:맺음:다]", true, true},
		{"3시다", "\n3[:수:십진]+(이)[ko:서술격:이(빠짐)]+시[ko:선어말:시]+다[ko:맺음:다]\n", false, true},
	}
	for _, c := range cases {
		text := streamText(r, c.sentence)
		if c.first {
			text = "\n" + strings.Join(bestLines(r, c.sentence), "\n") + "\n"
		}
		if got := strings.Contains(text, c.line); got != c.want {
			t.Errorf("%s: %q read %v, want %v (first %v)\n%s", c.sentence, c.line, got, c.want, c.first, text)
		}
	}
}
