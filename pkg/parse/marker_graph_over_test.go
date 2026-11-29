//ff:func feature=parse type=rule control=sequence
//ff:what TestMarkerGraphOver — the graph of 여 read after a nominal (어림:여) rebuts its claim with the force of a new word (no number stands on the word): it has one edge more than the graph of the same entry under another name, and its piece stands lower than 1 and above 0
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestMarkerGraphOver(t *testing.T) {
	over := &entry{name: overName, form: overForm, class: classParticle, after: rule.AfterAny, slot: rule.LinkSuffix}
	other := &entry{name: "보조사:여", form: overForm, class: classParticle, after: rule.AfterAny, slot: rule.LinkSuffix}
	if a, b := markerGraph(over, nil, nil, true), markerGraph(other, nil, nil, true); a != b+1 {
		t.Fatal("edges", a, b)
	}
	p := rule.Piece{Form: overForm, HasStem: true, Next: -1, Right: rule.RightDone}
	if v := verdict(over.g, p); v <= 0 || v >= 1 {
		t.Fatal("the rebuttal lowers the piece", v)
	}
	if v := verdict(other.g, p); v != 1 {
		t.Fatal("no rebuttal under another name", v)
	}
}
