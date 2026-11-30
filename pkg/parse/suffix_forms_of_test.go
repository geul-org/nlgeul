//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestSuffixFormsOf — the forms of the lines that bear the mark asked, in the order of the lines: a place (after a unit, with no number too), two syllables or more, right after a number; none where no line bears it
package parse

import (
	"slices"
	"testing"
)

func TestSuffixFormsOf(t *testing.T) {
	rows := []suffixRow{
		{entry: entry{form: "사"}, marks: suffixNoun | suffixNumber},
		{entry: entry{form: "용"}, marks: suffixNoun | suffixLong | suffixNumber},
		{entry: entry{form: "권"}, marks: suffixNoun | suffixLong},
		{entry: entry{form: "짜리"}, marks: suffixAfterUnit},
		{entry: entry{form: "당"}, marks: suffixBare},
	}
	for mark, want := range map[int][]string{
		suffixNumber:    {"사", "용"},
		suffixLong:      {"용", "권"},
		suffixAfterUnit: {"짜리"},
		suffixBare:      {"당"},
		suffixNoun:      {"사", "용", "권"},
	} {
		if got := suffixFormsOf(rows, mark); !slices.Equal(got, want) {
			t.Fatal(mark, got, want)
		}
	}
	if got := suffixFormsOf(rows[:3], suffixBare); got != nil {
		t.Fatal(got)
	}
}
