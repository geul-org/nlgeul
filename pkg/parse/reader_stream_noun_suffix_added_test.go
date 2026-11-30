//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamNounSuffixAdded — end to end with a small made-up word table, the suffixes added to the table of suffixes: right after a nominal of two syllables or more each is read as 접미:<form> and comes first, with particles and the copula after it (신고증을, 설정자가, 토지상에, 신고인이, 신고증이다, 설정자인); 증 after a number and its unit (제3호증의), 경 after a unit (10시경에), after a nominal (초순경) and right after a number, one a sign joins into a time too (15:00경에); 자 right after a number is a candidate (4자가: the unit 자 comes first); the suffix 대 of a range is read after a number and its unit (1990년대에) and right after a number, where the unit 대 of the same letters comes first and both stand (30대가, 제5대), and beside the particle 대로 after a unit (20명대로); 여 after a number is the suffix 접미:여 (these stand after a number with no word table too); where the stem and the suffix together are a word of the table (손해액) the whole word stays first and the suffix reading is a candidate behind it; after a nominal of one syllable (법증을) none is read, nor 증 right after a number (3증), nor any but the suffix 이 of a name with no word table
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamNounSuffixAdded(t *testing.T) {
	with, err := New(Options{Words: "testdata/words-affix.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	without, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ sentence, first, has string }{
		{"1990년대에 높다", "1990[:수:십진]+년[ko:단위:년]+대[ko:접미:대]+에[ko:부사격:에]", ""},
		{"30대가 높다", "30[:수:십진]+대[ko:단위:대]+가[ko:주격:가]", "30[:수:십진]+대[ko:접미:대]+가[ko:주격:가]"},
		{"20명대로 높다", "20[:수:십진]+명[ko:단위:명]+대로[ko:부사격:대로]", "20[:수:십진]+명[ko:단위:명]+대[ko:접미:대]+로[ko:부사격:로]"},
		{"제5대 높다", "제5[ko:차례:십진]+대[ko:단위:대]", "제5[ko:차례:십진]+대[ko:접미:대]"},
		{"10여 높다", "10[:수:십진]+여[ko:접미:여]", ""},
	} {
		first := "\n" + strings.Join(bestLines(with, c.sentence), "\n") + "\n"
		if all := streamText(with, c.sentence); !strings.Contains(first, "\n"+c.first+"\n") || !strings.Contains(all, c.has) || !strings.Contains(streamText(without, c.sentence), c.first) {
			t.Errorf("%s: %q is not first (with a word table and with none), or %q is no candidate\n%s", c.sentence, c.first, c.has, all)
		}
	}
	for _, c := range []struct {
		sentence, first, has string
		suffix               bool
	}{
		{"신고증을 높다", "신고[ko:열쇠:체언]+증[ko:접미:증]+을[ko:목적격:을]", "", true},
		{"설정자가 높다", "설정[ko:열쇠:체언]+자[ko:접미:자]+가[ko:주격:가]", "", true},
		{"토지상에 높다", "토지[ko:열쇠:체언]+상[ko:접미:상]+에[ko:부사격:에]", "", true},
		{"신고인이 높다", "", "신고[ko:열쇠:체언]+인[ko:접미:인]+이[ko:주격:이]", true},
		{"제3호증의 기재", "제3[ko:차례:십진]+호[ko:단위:호]+증[ko:접미:증]+의[ko:관형격:의]", "", true},
		{"10시경에 높다", "10[:수:십진]+시[ko:단위:시]+경[ko:접미:경]+에[ko:부사격:에]", "", true},
		{"초순경 높다", "초순[ko:열쇠:체언]+경[ko:접미:경]", "", true},
		{"신고증이다", "신고[ko:열쇠:체언]+증[ko:접미:증]+이[ko:서술격:이]+다[ko:맺음:다]", "", true},
		{"설정자인 것", "", "설정[ko:열쇠:체언]+자[ko:접미:자]+이[ko:서술격:이]+(ㄴ)[ko:꾸밈:ㄴ]", true},
		{"15:00경에 높다", "15:00[:수:시각]+경[ko:접미:경]+에[ko:부사격:에]", "", true},
		{"4자가 높다", "", "4[:수:십진]+자[ko:접미:자]+가[ko:주격:가]", true},
		{"손해액을 높다", "손해액[ko:열쇠:체언]+을[ko:목적격:을]", "손해[ko:열쇠:체언]+액[ko:접미:액]+을[ko:목적격:을]", true},
		{"법증을 높다", "", "", false},
		{"3증 높다", "", "", false},
	} {
		first := "\n" + strings.Join(bestLines(with, c.sentence), "\n") + "\n"
		if c.first != "" && !strings.Contains(first, "\n"+c.first+"\n") {
			t.Errorf("%s: %q is not first in\n%s", c.sentence, c.first, first)
		}
		all := streamText(with, c.sentence)
		if strings.Contains(all, "[ko:접미:") != c.suffix || (c.has != "" && !strings.Contains(all, c.has)) {
			t.Errorf("%s: a suffix read %v, want %v (and %q)\n%s", c.sentence, !c.suffix, c.suffix, c.has, all)
		}
		if bare := strings.ReplaceAll(streamText(without, c.sentence), "[ko:접미:이]", ""); strings.Contains(bare, "[ko:접미:") {
			t.Errorf("%s: a suffix read with no word table:\n%s", c.sentence, bare)
		}
	}
}
