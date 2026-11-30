//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestChainsDate — a particle chain right after a date written with full stops, its last full stop with it, is read once on that date (the tail names the date's letters as its stem and reads them as the date), beside the chain after the full stop read as a piece of the numbers' word (numberStop); after numbers that are no date there is no such tail
package parse

import "testing"

func TestChainsDate(t *testing.T) {
	var date, stop int
	for _, c := range scanOf("2005.3.1.부터").chains(11, 0, -1) {
		if c.label == dateName && c.only == "2005.3.1." && c.start == 9 && len(c.pieces) == 1 && c.pieces[0].text == "부터" {
			date++
		}
		if c.start == 8 && len(c.pieces) == 2 && c.pieces[0].text == "." {
			stop++
		}
	}
	if date != 1 || stop != 1 {
		t.Fatal(date, stop)
	}
	for _, c := range scanOf("13.40.부터").chains(8, 0, -1) {
		if c.label != "" {
			t.Fatal("no date", c)
		}
	}
}
