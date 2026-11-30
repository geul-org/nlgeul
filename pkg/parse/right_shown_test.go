//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestRightShown — a closing of whole syllables is printed as its form (습니다); one under the syllable before it has its final consonant in brackets first ((ㄹ)게, (ㅁ) with no syllable), and the fused 어/아 closing its 어 ((어)서); the closings of the tables print so too
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestRightShown(t *testing.T) {
	cases := []struct {
		e    *entry
		want string
	}{
		{&entry{form: "습니다"}, "습니다"},
		{&entry{form: "게", lead: rule.JongL}, "(ㄹ)게"},
		{&entry{form: "", lead: rule.JongM}, "(ㅁ)"},
		{&entry{form: "서", lead: rule.LeadVowel}, "(어)서"},
		{closingByName("맺음:ㄹ게"), "(ㄹ)게"},
		{closingByName("맺음:습니다"), "습니다"},
		{closingByName("이름:음"), "음"},
		{closingByName("맺음:어서(합침)"), "(어)서"},
	}
	for _, c := range cases {
		if got := rightShown(c.e); got != c.want {
			t.Errorf("%+v: %q", c.e, got)
		}
	}
}
