//ff:func feature=parse type=reader control=sequence
//ff:what TestReadGroup — the two case candidates of 이 after a stem come back as one piece each, with the suffix 이 of a name that ends the unit's letters (called), and before another particle only the suffix 이 stands; an entry of another class, one that is not placed and one that is defeated are left out; a shortened closing is not read right before a particle, but is before 요
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestReadGroup(t *testing.T) {
	sc := scanOf("곰이")
	pieces, from, starts := sc.readGroup(classParticle, 2, -1, false)
	if len(pieces) != 3 || pieces["·이·1·주격:이"].names != "주격:이" || pieces["·이·1·보격:이"].names != "보격:이" || pieces["·이·0·접미:이"].names != "접미:이" || pieces["·이·1·주격:이"].verdict != 1 || starts["·이·1·보격:이"] != 1 || from["·이·1·주격:이"].slot != rule.LinkCase || !from["·이·0·접미:이"].called {
		t.Fatal("one piece for each name", pieces)
	}
	if inner, _, _ := sc.readGroup(classParticle, 2, rule.LinkCase, false); len(inner) != 1 || inner["·이·0·접미:이"].names != "접미:이" {
		t.Fatal(inner)
	}
	if pieces, _, _ = sc.readGroup(classParticle, 1, -1, false); len(pieces) != 0 {
		t.Fatal(pieces)
	}
	if pieces, _, _ = scanOf("나은").readGroup(classParticle, 2, -1, false); len(pieces) != 0 {
		t.Fatal("은 after a vowel", pieces)
	}
	if pieces, _, _ = sc.readGroup(classClosing, 2, -1, false); len(pieces) != 0 {
		t.Fatal(pieces)
	}
	wide := wordsScan("하래가", layerCost)
	if pieces, _, _ = wide.readGroup(classClosing, 2, -1, false); pieces["·래·0·앞말:용언·맺음:래(라고 해)"].names != "" {
		t.Fatal("before a particle", pieces)
	}
	if pieces, _, _ = wide.readGroup(classClosing, 2, -1, true); pieces["·래·0·앞말:용언·맺음:래(라고 해)"].names != "맺음:래(라고 해)" {
		t.Fatal("before 요", pieces)
	}
}
