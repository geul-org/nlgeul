//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestSaisiotCandidatesLines — end to end with the small word table of 사이시옷 (rows of the words in the sentences): 전셋값, 장맛비, 아랫목, 전깃불, 배춧잎 (ㄴㄴ added), 처갓집 and 머릿결 come first as one nominal bound by 사이시옷 (전깃불+이, not 전깃불이 whole, which stays a candidate below), with the new word of the same letters still a candidate (전셋값+이); 짜릿함, 오붓한 (ㅎ), 아랫층 (ㅊ, a new word first), 할것이라고 (하+(ㄹ) 것+이+라고: 것 뒤의 인용 조사는 thingQuoteRule이 깎는다), 이것밖엔 (이것 밖+엔), 오얏나무 (오얏 나무), 나뭇가지 (the table's word), 귓밥 and 헛기침 (a front of one syllable) have no reading of 사이시옷
package parse

import (
	"slices"
	"strings"
	"testing"
)

func TestSaisiotCandidatesLines(t *testing.T) {
	r := streamReader(t, "words-saisiot.tsv")
	cases := []struct {
		text  string
		first []string // the best of a word each; "a|b" when either is (the two of the same lambda)
		also  []string // candidates that are among the lines
	}{
		{"전셋값이 올랐다.", []string{"전셋값[ko:사이시옷:ㅅ]+이[ko:주격:이]|전셋값[ko:사이시옷:ㅅ]+이[ko:보격:이]"}, []string{"전셋값[ko:추정:체언]+이[ko:주격:이]"}},
		{"장맛비가 내렸다.", []string{"장맛비[ko:사이시옷:ㅅ]+가[ko:주격:가]|장맛비[ko:사이시옷:ㅅ]+가[ko:보격:가]"}, nil},
		{"아랫목에 앉았다.", []string{"아랫목[ko:사이시옷:ㅅ]+에[ko:부사격:에]"}, nil},
		{"전깃불이 꺼졌다.", []string{"전깃불[ko:사이시옷:ㅅ]+이[ko:주격:이]|전깃불[ko:사이시옷:ㅅ]+이[ko:보격:이]"}, []string{"전깃불이[ko:사이시옷:ㅅ]", "전깃불[ko:추정:체언]+이[ko:주격:이]"}},
		{"배춧잎을 씻었다.", []string{"배춧잎[ko:사이시옷:ㅅ]+을[ko:목적격:을]"}, nil},
		{"처갓집에 갔다.", []string{"처갓집[ko:사이시옷:ㅅ]+에[ko:부사격:에]"}, nil},
		{"머릿결이 곱다.", []string{"머릿결[ko:사이시옷:ㅅ]+이[ko:주격:이]|머릿결[ko:사이시옷:ㅅ]+이[ko:보격:이]"}, nil},
		{"짜릿함을 느꼈다.", nil, nil},
		{"오붓한 시간", nil, nil},
		{"아랫층에 산다.", []string{"아랫층[ko:추정:체언]+에[ko:부사격:에]"}, nil},
		{"할것이라고 했다.", []string{"하[ko:열쇠:동사]+(ㄹ)[ko:꾸밈:ㄹ]", "것[ko:의존명사:것]+이[ko:서술격:이]+라고[ko:맺음:라고]"}, nil},
		{"이것밖엔 없다.", []string{"이것[ko:열쇠:체언]", "밖[ko:열쇠:체언]+엔[ko:부사격:엔]"}, nil},
		{"오얏나무 아래", []string{"오얏[ko:열쇠:체언]", "나무[ko:열쇠:체언]"}, nil},
		{"나뭇가지가 흔들렸다.", []string{"나뭇가지[ko:열쇠:체언]+가[ko:주격:가]"}, nil},
		{"귓밥을 팠다.", nil, nil},
		{"헛기침을 했다.", nil, nil},
	}
	for _, c := range cases {
		nodes := flatNodes(r, c.text, true)
		lines := streamText(r, c.text)
		best := func(w string) bool {
			return slices.ContainsFunc(strings.Split(w, "|"), func(alt string) bool {
				return slices.ContainsFunc(nodes, func(n string) bool { return strings.HasSuffix(n, "} "+alt) })
			})
		}
		if i := slices.IndexFunc(c.first, func(w string) bool { return !best(w) }); i >= 0 {
			t.Errorf("%s: %s not first\n%v", c.text, c.first[i], nodes)
		}
		if i := slices.IndexFunc(c.also, func(w string) bool { return !strings.Contains(lines, "\n"+w+"\n") }); i >= 0 {
			t.Errorf("%s: no %s\n%s", c.text, c.also[i], lines)
		}
		if want := len(c.first) > 0 && strings.Contains(c.first[0], saisiotName); strings.Contains(lines, saisiotName) != want {
			t.Errorf("%s: a reading of 사이시옷 should be there: %v\n%s", c.text, want, lines)
		}
	}
}
