//ff:func feature=parse type=reader control=sequence
//ff:what TestSpacingMyriad — article 44 (the only rule on): 삼억오천만원을 is parted after 삼억 (삼억 오천만+원+을, the first word a new word); 오천만원을 has one group and reads the same on or off
package parse

import (
	"slices"
	"testing"
)

func TestSpacingMyriad(t *testing.T) {
	on, off := spacingReader(t, "words-spacing.tsv", "44"), spacingReader(t, "words-spacing.tsv")
	if !branchLines(on, "삼억오천만원을")["삼억[ko:추정:체언] 오천만[ko:수:한글십진]+원[ko:단위:원]+을[ko:목적격:을]"] || branchLines(off, "삼억오천만원을")["삼억[ko:추정:체언] 오천만[ko:수:한글십진]+원[ko:단위:원]+을[ko:목적격:을]"] {
		t.Fatal(branchLines(on, "삼억오천만원을"))
	}
	if !slices.Equal(on.BoxLines("오천만원을", false, 0), off.BoxLines("오천만원을", false, 0)) {
		t.Fatal("one group")
	}
}
