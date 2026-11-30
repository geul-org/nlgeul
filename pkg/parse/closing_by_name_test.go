//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestClosingByName — the entry of the closing tables with the name asked: ㄹ게 under the final consonant ㄹ, 습니다 after a consonant, the 으 form 으려고, the nominal closing 음, 어서 whole and fused; of the two rows named 예요 the first (after a vowel); nil for a name the closing tables do not have (the empty name, one made up, a particle's, a contracted form's)
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestClosingByName(t *testing.T) {
	cases := []struct {
		name  string
		form  string
		lead  int
		after int
	}{
		{"맺음:ㄹ게", "게", rule.JongL, rule.AfterAny},
		{"맺음:습니다", "습니다", 0, rule.AfterBatchim},
		{"맺음:으려고", "으려고", 0, rule.AfterHard},
		{"이름:음", "음", 0, rule.AfterHard},
		{"맺음:어서", "어서", 0, rule.AfterAny},
		{"맺음:어서(합침)", "서", rule.LeadVowel, rule.AfterAny},
		{"맺음:예요", "예요", 0, rule.AfterVowel},
	}
	for _, c := range cases {
		e := closingByName(c.name)
		if e == nil || e.name != c.name || e.class != classClosing || e.form != c.form || e.lead != c.lead || e.after != c.after {
			t.Errorf("%s: %+v", c.name, e)
		}
	}
	for _, none := range []string{"", "맺음:없음", "주격:가", "꾸밈:ㄴ단(ㄴ다는)"} {
		if e := closingByName(none); e != nil {
			t.Errorf("%q: %+v", none, e)
		}
	}
}
