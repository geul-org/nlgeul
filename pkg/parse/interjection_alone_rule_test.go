//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestInterjectionAloneRule — the rule is named as the trace prints it, adds bonusOverCount, waits for nothing, and speaks of a candidate that reads letters the word table gives as a nominal and as an interjection as the word of the table that stands alone (열쇠:감탄사, 열쇠:전치사, 열쇠:접속사) with no particle; not the nominal of those letters, not one with a particle, not the interjection of letters the table gives as an interjection only, nor of letters of a closed set (네, a pronoun of the closed set)
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestInterjectionAloneRule(t *testing.T) {
	lex := map[string]word{"so": {kinds: kindNominal | kindConjunction}, "on": {kinds: kindNominal | kindPreposition}, "흠": {kinds: kindNominal | kindInterjection}, "아이고": {kinds: kindInterjection}, "네": {kinds: kindNominal | kindInterjection}}
	r := interjectionAloneRule(lex, map[string]int{"네": kindNominal})
	if r.name != ruleInterjectionAlone || r.bonus != bonusOverCount || r.graph == nil || r.waits != nil {
		t.Fatalf("%+v", r)
	}
	for _, c := range []struct {
		near rule.Near
		want bool
	}{
		{rule.Near{Stem: "흠", Kind: "열쇠:감탄사"}, true},
		{rule.Near{Stem: "so", Kind: "열쇠:접속사"}, true},
		{rule.Near{Stem: "on", Kind: "열쇠:전치사"}, true},
		{rule.Near{Stem: "흠", Kind: "열쇠:체언"}, false},
		{rule.Near{Stem: "흠", Kind: "열쇠:감탄사", Last: "보조사:은", Marks: "보조사:은"}, false},
		{rule.Near{Stem: "아이고", Kind: "열쇠:감탄사"}, false},
		{rule.Near{Stem: "네", Kind: "열쇠:감탄사"}, false},
	} {
		if r.about(c.near) != c.want {
			t.Errorf("about(%+v), want %v", c.near, c.want)
		}
	}
}
