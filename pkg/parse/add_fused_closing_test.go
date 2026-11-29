//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestAddFusedClosing — a fused form whose second piece is a closing (아냐: 아니 and the closing 야) has an entry of the class of closings, which makes a predicate tail, and its graph lets it stand at the end of its word and not before a particle; a fused form with a particle under it keeps the class of particles (이게)
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestAddFusedClosing(t *testing.T) {
	ix, err := newIndex(Options{})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]*entry{}
	for i, c := range ix.contracts {
		seen[c.form] = ix.fixed[i]
	}
	closing, particle := seen["아냐"], seen["이게"]
	if closing == nil || closing.class != classClosing || closing.name != "줄임:아냐" || tailOf(closing) != rule.TailPred {
		t.Fatal("아냐 holds a closing", closing)
	}
	if particle == nil || particle.class != classParticle || tailOf(particle) != rule.TailCase {
		t.Fatal("이게 holds a particle", particle)
	}
	slot := linkOf("맺음", "야", closing.slot)
	if v, _ := verdictOf(closing.g, rule.Piece{Form: "아냐", HasStem: true, Slot: slot, Next: -1}, "", false); v <= 0 {
		t.Fatal("at the end of its word", v)
	}
	for _, next := range []int{rule.LinkYo, rule.LinkTopic} {
		if v, _ := verdictOf(closing.g, rule.Piece{Form: "아냐", HasStem: true, Slot: slot, Next: next}, "", false); v > 0 {
			t.Fatal("before a particle", next, v)
		}
	}
}
