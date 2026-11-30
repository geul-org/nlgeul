//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestMarkerGraphQuoteShut — the graph of a particle read only right after a quotation mark that may close (the 고 of quotation) stands only on a piece told that such a mark stands right before it, and has one edge more than the same entry without the mark, which stands either way
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestMarkerGraphQuoteShut(t *testing.T) {
	quoted := &entry{name: quoteGoName, form: "고", class: classParticle, slot: rule.LinkAdv, quoted: true}
	plain := &entry{name: quoteGoName, form: "고", class: classParticle, slot: rule.LinkAdv}
	if n, m := markerGraph(quoted, nil, nil, false), markerGraph(plain, nil, nil, false); n != m+1 {
		t.Fatal(n, m)
	}
	at := func(shut bool) rule.Piece {
		return rule.Piece{Form: "고", HasStem: true, Prev: '"', Slot: rule.LinkAdv, Next: -1, QuoteShut: shut}
	}
	for _, c := range []struct {
		e    *entry
		p    rule.Piece
		want bool
	}{
		{quoted, at(true), true},
		{quoted, at(false), false},
		{plain, at(true), true},
		{plain, at(false), true},
	} {
		if got := verdict(c.e.g, c.p) > 0; got != c.want {
			t.Errorf("%+v on %+v: %v, want %v", c.e, c.p, got, c.want)
		}
	}
}
