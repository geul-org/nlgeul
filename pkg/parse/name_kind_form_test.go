//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestNameKindForm — a candidate as the rules know it: kind:form with no system, a kind alone without a colon, a form that is a colon after the kind's colon, and nothing for the empty candidate
package parse

import "testing"

func TestNameKindForm(t *testing.T) {
	cases := map[Name]string{
		{"주격", "가"}:   "주격:가",
		{"열쇠", "체언"}:  "열쇠:체언",
		{"기호", "마침표"}: "기호:마침표",
		{"사건", ""}:    "사건",
		{"시각", ":"}:   "시각::",
		{}:            "",
	}
	for in, want := range cases {
		if got := in.kindForm(); got != want {
			t.Errorf("%#v is %q, want %q", in, got, want)
		}
	}
}
