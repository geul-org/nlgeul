//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestPieceMiss — a piece is read by the kind of its label: 열쇠 as a stem of its kind (keyMiss), a closed set's kind as a stem of the set (closedMiss), 맺음, 꾸밈 and 이름 as a closing of the tables (closingMiss); a piece of another kind (관형격, a sign of no system) is kept with why and put in as nothing; an error of the reader of its kind comes back
package parse

import (
	"strings"
	"testing"
)

func TestPieceMiss(t *testing.T) {
	cases := []struct {
		wrong string
		p     readPiece
		want  missLine
	}{
		{"해모글로빈", readPiece{text: "헤모글로빈", name: "ko:열쇠:체언"}, missLine{stem: true, right: "헤모글로빈", kind: kindNominal}},
		{"꺼", readPiece{text: "거", name: "ko:의존명사:거"}, missLine{stem: true, right: "거", kind: kindNominal}},
		{"줘", readPiece{text: "주", name: "ko:보조 용언:주"}, missLine{stem: true, right: "주", kind: kindVerb}},
		{"그리구", readPiece{text: "그리고", name: "ko:접속 부사:그리고"}, missLine{stem: true, right: "그리고", kind: kindAdverb}},
		{"ㄹ께", readPiece{hidden: "ㄹ", text: "게", name: "ko:맺음:ㄹ게"}, missLine{closing: true, form: "께", lead: jongL, name: "맺음:ㄹ게"}},
		{"눈", readPiece{text: "는", name: "ko:꾸밈:는"}, missLine{closing: true, form: "눈", name: "꾸밈:는"}},
		{"슴", readPiece{text: "음", name: "ko:이름:음"}, missLine{closing: true, form: "슴", name: "이름:음"}},
	}
	for _, c := range cases {
		c.want.wrong, c.want.pieces = c.wrong, 1
		if got, err := pieceMiss(missLine{wrong: c.wrong, pieces: 1}, c.p); err != nil || got != c.want {
			t.Errorf("%s: %+v %v", c.wrong, got, err)
		}
	}
	for wrong, p := range map[string]readPiece{"에": {text: "의", name: "ko:관형격:의"}, ",": {text: ".", name: ":기호:마침표"}} {
		got, err := pieceMiss(missLine{wrong: wrong, pieces: 1}, p)
		if err != nil || got.stem || got.closing || got.wrong != wrong || !strings.Contains(got.why, "후보로 끼우지 않는다") {
			t.Errorf("%s: %+v %v", wrong, got, err)
		}
	}
	_, err := pieceMiss(missLine{wrong: "꺼"}, readPiece{hidden: "ㄹ", text: "거", name: "ko:열쇠:체언"})
	errHas(t, err, "열쇠의 무엇은")
	_, err = pieceMiss(missLine{wrong: "꺼"}, readPiece{text: "고양이", name: "ko:의존명사:고양이"})
	errHas(t, err, "닫힌 집합 의존명사")
	_, err = pieceMiss(missLine{wrong: "께"}, readPiece{text: "게", name: "ko:맺음:ㄹ게"})
	errHas(t, err, "(ㄹ)게로 찍는다")
}
