//ff:func feature=parse type=reader control=sequence
//ff:what TestNounSuffixesOf — of the lines of the table of suffixes only those whose place is after a nominal are given, as their particles, in the order of the lines; none from no line
package parse

import "testing"

func TestNounSuffixesOf(t *testing.T) {
	rows := []suffixRow{
		{entry: entry{name: "접미:률", form: "률"}, marks: suffixNoun},
		{entry: entry{name: "접미:짜리", form: "짜리"}, marks: suffixAfterUnit},
		{entry: entry{name: "접미:용", form: "용"}, marks: suffixNoun | suffixLong | suffixNumber},
		{entry: entry{name: "접미:당", form: "당"}, marks: suffixBare},
	}
	got := nounSuffixesOf(rows)
	if len(got) != 2 || got[0].name != "접미:률" || got[1].name != "접미:용" {
		t.Fatal(got)
	}
	if got := nounSuffixesOf(nil); got != nil {
		t.Fatal(got)
	}
}
