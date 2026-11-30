//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestAskClosingsQuestion — the closings 냐, 느냐 and 는가 take the particles of askParticles as 는지 does, 의 among them (는가+의), and 로 (냐+로), not 과 or 에서: 옳으냐에, 버티느냐가, 하느냐를, 가느냐도; ㄴ가 and 은가, the forms of 는가 after an adjective's stem and the copula, take them too (옳은가에), and ㄹ까 does not
package parse

import (
	"strings"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestAskClosingsQuestion(t *testing.T) {
	ix := &index{byKey: map[rune][]*entry{}, words: map[string]*entry{}, closed: map[string]int{}}
	ix.addClosings()
	for _, c := range [][2]string{{"맺음:냐", "에"}, {"맺음:느냐", "가"}, {"맺음:느냐", "를"}, {"맺음:는가", "에"}, {"맺음:냐", "와"}, {"맺음:는가", "도"}, {"맺음:는가", "의"}, {"맺음:냐", "로"}, {"맺음:ㄴ가", "에"}, {"맺음:은가", "를"}} {
		if v, _ := verdictOf(ix.askAux.g, rule.Piece{Form: c[1], Before: c[0], HasStem: true, Next: -1}, "", false); v <= 0 {
			t.Errorf("%s takes %s", c[0], c[1])
		}
	}
	for _, c := range [][2]string{{"맺음:느냐", "과"}, {"맺음:냐", "에서"}, {"맺음:ㄴ가", "에서"}, {"맺음:ㄹ까", "에"}} {
		if v, _ := verdictOf(ix.askAux.g, rule.Piece{Form: c[1], Before: c[0], HasStem: true, Next: -1}, "", false); v > 0 {
			t.Errorf("%s takes no %s", c[0], c[1])
		}
	}
	r, _ := New(Options{Words: "testdata/words.tsv"})
	r.ix.lex["옳"] = word{kinds: kindAdj, count: 50, by: [8]int{0, 0, 50}}
	r.ix.lex["버티"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	for in, want := range map[string]string{
		"옳으냐에":  "옳[ko:열쇠:형용사]+으[ko:이음:으]+냐[ko:맺음:냐]+에[ko:부사격:에]",
		"버티느냐가": "버티[ko:열쇠:동사]+느냐[ko:맺음:느냐]+가[ko:주격:가]",
		"하느냐를":  "하[ko:열쇠:동사]+느냐[ko:맺음:느냐]+를[ko:목적격:를]",
		"가느냐도":  "가[ko:열쇠:동사]+느냐[ko:맺음:느냐]+도[ko:보조사:도]",
		"가는가에":  "가[ko:열쇠:동사]+는가[ko:맺음:는가]+에[ko:부사격:에]",
		"가느냐로":  "가[ko:열쇠:동사]+느냐[ko:맺음:느냐]+로[ko:부사격:로]",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %s\n%s", in, want, got)
		}
	}
	if got := streamText(r, "옳은가에"); !strings.Contains(got, "옳[ko:열쇠:형용사]+은가[ko:맺음:은가]+에[ko:부사격:에]") {
		t.Fatal("은가 takes a particle as 는가 does\n" + got)
	}
}
