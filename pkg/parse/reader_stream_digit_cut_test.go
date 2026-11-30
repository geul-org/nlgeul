//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamDigitCut — the digits a run of Latin letters ends in are read as a number of their own before a unit written in Hangul (box 12개; pq 12개 with letters no table lists), and the run as a whole stays a stem with the letters after it a word of their own; where the whole run is a word of the table (kit7) that word stands first and the number stays a candidate; the unit is never read on the whole run, and the run before any other letter is not cut
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamDigitCut(t *testing.T) {
	r := streamReader(t, "words-number-inside.tsv")
	cases := []struct {
		sentence string
		has      []string
		lacks    []string
	}{
		{"box12개가", []string{"\nbox[ko:열쇠:체언] 12[:수:십진]+개[ko:단위:개]+가[ko:주격:가]\n", "\nbox12[:열:영숫자] 개[ko:열쇠:체언]+가[ko:주격:가]\n"}, []string{"box12[:열:영숫자]+개[ko:단위:개]"}},
		{"pq12개가", []string{"\npq[:열:영숫자] 12[:수:십진]+개[ko:단위:개]+가[ko:주격:가]\n", "\npq12[:열:영숫자] 개[ko:열쇠:체언]+가[ko:주격:가]\n"}, []string{"pq12[:열:영숫자]+개[ko:단위:개]"}},
		{"kit7개", []string{"\nkit7[ko:열쇠:체언] 개[ko:열쇠:체언]\n", " 7[:수:십진]+개[ko:단위:개]\n"}, []string{"kit7[ko:열쇠:체언]+개[ko:단위:개]"}},
		{"box12를", []string{"\nbox12[:열:영숫자]+를[ko:목적격:를]\n"}, []string{"12[:수:십진]"}},
	}
	for _, c := range cases {
		checkLines(t, c.sentence, streamText(r, c.sentence), c.has, c.lacks)
	}
	if first := "\n" + strings.Join(bestLines(r, "kit7개"), "\n") + "\n"; !strings.Contains(first, "kit7[ko:열쇠:체언] 개[ko:열쇠:체언]") {
		t.Fatal("the word of the table is not first:", first)
	}
	if first := "\n" + strings.Join(bestLines(r, "box12개가"), "\n") + "\n"; !strings.Contains(first, "box[ko:열쇠:체언] 12[:수:십진]+개[ko:단위:개]+가[ko:주격:가]") {
		t.Fatal("the number and its unit are not first:", first)
	}
}
