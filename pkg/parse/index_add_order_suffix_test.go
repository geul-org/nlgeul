//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestAddOrderSuffix — with a word table 째 has an entry named as the 째 after a number is, a particle in the place of a suffix whose word before must pass the graph of a suffix; end to end it is read right after a nominal of the table (팀째, 팀째+에, 팀째+(이)+다), not where the stem and 째 are a word of the table, not after a word the table does not hold, and not with no word table
package parse

import (
	"strings"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestAddOrderSuffix(t *testing.T) {
	ix, err := newIndex(Options{Words: "testdata/words-apart-forms.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	var e *entry
	for _, c := range ix.byKey['째'] {
		if c.name == orderName && c.class == classParticle {
			e = c
		}
	}
	if e == nil || e.form != "째" || e.slot != rule.LinkSuffix || e.gate != ix.suffixGate || e.g == nil {
		t.Fatal(e)
	}
	r, err := New(Options{Words: "testdata/words-apart-forms.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"석 단째 높다": "\n단[ko:열쇠:체언]+째[ko:차례:째]\n",
		"단째에 높다":  "\n단[ko:열쇠:체언]+째[ko:차례:째]+에[ko:부사격:에]\n",
		"두 그릇째다":  "\n그릇[ko:열쇠:체언]+째[ko:차례:째]+(이)[ko:서술격:이(빠짐)]+다[ko:맺음:다]\n",
		"두 그릇째이다": "\n그릇[ko:열쇠:체언]+째[ko:차례:째]+이[ko:서술격:이]+다[ko:맺음:다]\n",
		"3번째에 높다": "\n3[:수:십진]+번[ko:단위:번]+째[ko:차례:째]+에[ko:부사격:에]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	for _, in := range []string{"두 달째 높다", "뷁째 높다"} {
		if got := streamText(r, in); strings.Contains(got, "+째[ko:차례:째]") {
			t.Errorf("%s: 째 cut off a word of the table or a word it does not hold\n%s", in, got)
		}
	}
	bare, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := streamText(bare, "단째에 높다"); strings.Contains(got, "단[ko:열쇠:체언]+째") {
		t.Errorf("read with no word table\n%s", got)
	}
}
