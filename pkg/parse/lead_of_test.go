//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestLeadOf — a form is read into its lead and its syllables (면 whole, ㄴ다 and ㄹ께 under a final consonant, 어/아서 after 어/아/여, ㅁ a lead alone, the empty form nothing); a form whose letters after the lead are not all Hangul syllables (a Latin letter, ㅎ, a space, a lead written twice) gives false with no lead and no syllables
package parse

import "testing"

func TestLeadOf(t *testing.T) {
	cases := []struct {
		in   string
		lead int
		form string
	}{
		{"면", leadNone, "면"},
		{"읍니다", leadNone, "읍니다"},
		{"ㄴ다", jongN, "다"},
		{"ㄹ께", jongL, "께"},
		{"ㅂ시다", jongB, "시다"},
		{"ㅆ다", jongSS, "다"},
		{"ㅁ", jongM, ""},
		{"어/아서", leadA, "서"},
		{"", leadNone, ""},
	}
	for _, c := range cases {
		if lead, form, ok := leadOf(c.in); !ok || lead != c.lead || form != c.form {
			t.Errorf("%q: %d %q %v", c.in, lead, form, ok)
		}
	}
	for _, bad := range []string{"a", "ㄹa", "ㅎ다", "께 다", "ㄹㄹ게", "어/아/"} {
		if lead, form, ok := leadOf(bad); ok || lead != 0 || form != "" {
			t.Errorf("%q accepted: %d %q", bad, lead, form)
		}
	}
}
