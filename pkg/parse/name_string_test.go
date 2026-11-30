//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestNameString — a candidate prints as its label, system:kind:form (ko:주격:가, en:열쇠:전치사, md:제목:3, and an empty system before the colon for a name of no system: :기호:마침표, :열기:7 of an open kind); a name the table of systems does not hold prints as the rules know it (a kind alone, a form that is a colon, a kind the table lacks), and the empty candidate as nothing
package parse

import "testing"

func TestNameString(t *testing.T) {
	cases := map[Name]string{
		{"주격", "가"}:   "ko:주격:가",
		{"열쇠", "체언"}:  "ko:열쇠:체언",
		{"열쇠", "전치사"}: "en:열쇠:전치사",
		{"기호", "마침표"}: ":기호:마침표",
		{"열기", "7"}:   ":열기:7",
		{"제목", "3"}:   "md:제목:3",
		{"사건", "가합"}:  "ko:사건:가합",
		{"사건", ""}:    "사건",
		{"시각", ":"}:   "시각::",
		{"없는갈래", "것"}: "없는갈래:것",
		{}:            "",
	}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("%#v prints %q, want %q", in, got, want)
		}
	}
}
