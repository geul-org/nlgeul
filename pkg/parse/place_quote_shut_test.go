//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestPlaceQuoteShut — a whole form right after a quotation mark that may close what is quoted is told so (QuoteShut): the marks drawn as closing ones (quoteShuts) and those drawn as opening ones that a text writes where the closing one belongs (swapShuts: “ ‘); one right after a bracket or a Hangul syllable, and a form at the head of its unit, are not
package parse

import "testing"

func TestPlaceQuoteShut(t *testing.T) {
	quote := &entry{name: quoteGoName, form: "고", class: classParticle}
	for _, c := range []struct {
		in   string
		want bool
	}{
		{"간다\"고", true},
		{"간다’고", true},
		{"간다」고", true},
		{"간다“고", true},
		{"간다‘고", true},
		{"간다)고", false},
		{"간다「고", false},
		{"간다가고", false},
	} {
		n := len([]rune(c.in))
		start, p, ok := scanOf(c.in).place(quote, n, false)
		if !ok || start != n-1 || p.QuoteShut != c.want {
			t.Errorf("%q: QuoteShut %v, want %v (start %d, ok %v)", c.in, p.QuoteShut, c.want, start, ok)
		}
	}
	if _, p, ok := scanOf("고").place(quote, 1, false); !ok || p.QuoteShut {
		t.Error("a form at the head of its unit stands after no quotation mark", p, ok)
	}
}
