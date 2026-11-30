//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestSystemSetOf — the system of a kind and form the table holds (ko, an empty system), of any form of an open kind, and none for a kind alone, a form of a closed kind the table lacks, a kind it lacks and the empty name
package parse

import "testing"

func TestSystemSetOf(t *testing.T) {
	s := systemSet{pairs: map[Name]string{{"주격", "가"}: "ko", {"기호", "마침표"}: ""}, open: map[string]string{"열기": "", "제목": "md"}}
	if got, ok := s.of(Name{"주격", "가"}); !ok || got != "ko" {
		t.Fatal(got, ok)
	}
	if got, ok := s.of(Name{"기호", "마침표"}); !ok || got != "" {
		t.Fatal(got, ok)
	}
	if got, ok := s.of(Name{"제목", "12"}); !ok || got != "md" {
		t.Fatal(got, ok)
	}
	for _, n := range []Name{{"제목", ""}, {"주격", "이"}, {"없음", "것"}, {}} {
		if got, ok := s.of(n); ok || got != "" {
			t.Fatal(n, got, ok)
		}
	}
}
