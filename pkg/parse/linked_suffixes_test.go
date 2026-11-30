//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestLinkedSuffixes — of the suffixes given only those that particles follow are named, in their order, and none from none; with the table held in the program the copula stands after 률, 사 and the added 증 and 법 and not after 당 (which ends its word), and the three suffixes of the particle table and the 째 read after a nominal stay among them
package parse

import (
	"slices"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestLinkedSuffixes(t *testing.T) {
	got := linkedSuffixes([]entry{{name: "접미:률", slot: rule.LinkSuffix}, {name: "접미:당", slot: rule.LinkLast}, {name: "접미:용", slot: rule.LinkSuffix}})
	if !slices.Equal(got, []string{"접미:률", "접미:용"}) {
		t.Fatal(got)
	}
	if got := linkedSuffixes(nil); got != nil {
		t.Fatal(got)
	}
	for _, name := range []string{"접미:들", "접미:씩", "접미:끼리", "접미:률", "접미:율", "접미:사", "접미:용", "접미:별", "접미:제", "접미:권", "접미:증", "접미:법", "접미:자", "접미:장", orderName} {
		if !slices.Contains(copulaSuffixes, name) {
			t.Error("the copula does not stand after", name)
		}
	}
	if slices.Contains(copulaSuffixes, "접미:당") || slices.Contains(copulaSuffixes, "접미:짜리") {
		t.Fatal("a suffix that ends its word, or one read after a unit", copulaSuffixes)
	}
}
