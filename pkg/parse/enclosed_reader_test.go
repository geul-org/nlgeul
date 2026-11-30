//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestEnclosedReader — a circled or parenthesized number is read as a number with a particle, a unit or an order after it, as a digit is, a parenthesized Hangul letter is a sign named 괄호:한글 (one piece for each letter) and no number, and circled Hangul and Latin letters are no number
package parse

import (
	"strings"
	"testing"
)

func TestEnclosedReader(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		"①":    "①[:원:수]",
		"⑴":    "⑴[:괄호:수]",
		"㉑":    "㉑[:원:수]",
		"㊿":    "㊿[:원:수]",
		"⑦의":   "⑦[:원:수]+의[ko:관형격:의]",
		"①은":   "①[:원:수]+은[ko:보조사:은]",
		"②번으로": "②[:원:수]+번[ko:단위:번]+으로[ko:부사격:으로]",
		"③째":   "③[:원:수]+째[ko:차례:째]",
		"①이다":  "①[:원:수]+이[ko:서술격:이]+다[ko:맺음:다]",
		"사실⑤":  " ⑤[:원:수]",
		"㈎":    "㈎[:괄호:한글]",
		"㈜":    "㈜[:괄호:한글]",
		"㈎㈏":   "㈏[:괄호:한글]",
	} {
		if got := streamText(r, text); !strings.Contains(got, want) {
			t.Errorf("%s: want %s in\n%s", text, want, got)
		}
	}
	for _, text := range []string{"ⓐ", "㉠", "㈎", "㈎㈏"} {
		if got := streamText(r, text); strings.Contains(got, ":수:") {
			t.Errorf("%s is no number: %s", text, got)
		}
	}
}
