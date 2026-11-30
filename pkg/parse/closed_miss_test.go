//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestClosedMiss — a piece that is a word of a closed set makes the line a stem's, with the word as its right form and the kind of the set (의존명사 거 a nominal, 보조 용언 주 a verb, 관형사 이 a determiner, 접속 부사 그리고 an adverb); a word the set does not have, letters other than the label's word and a hidden letter are errors that name the set and leave the line empty
package parse

import "testing"

func TestClosedMiss(t *testing.T) {
	m := missLine{wrong: "꺼", pieces: 1}
	got, err := closedMiss(m, readPiece{text: "거", name: "ko:의존명사:거", wrote: "꺼", marked: true}, Name{"의존명사", "거"})
	if err != nil || got != (missLine{wrong: "꺼", pieces: 1, stem: true, right: "거", kind: kindNominal}) {
		t.Fatal(got, err)
	}
	for _, c := range []struct {
		set, word string
		kind      int
	}{{"보조 용언", "주", kindVerb}, {"관형사", "이", kindDeterminer}, {"접속 부사", "그리고", kindAdverb}} {
		got, err := closedMiss(m, readPiece{text: c.word}, Name{c.set, c.word})
		if err != nil || !got.stem || got.right != c.word || got.kind != c.kind || got.wrong != "꺼" {
			t.Errorf("%s %s: %+v %v", c.set, c.word, got, err)
		}
	}
	for _, c := range []struct {
		p readPiece
		n Name
	}{
		{readPiece{text: "고양이"}, Name{"의존명사", "고양이"}},
		{readPiece{text: "것"}, Name{"의존명사", "거"}},
		{readPiece{hidden: "ㄹ", text: "거"}, Name{"의존명사", "거"}},
	} {
		got, err := closedMiss(m, c.p, c.n)
		if got != (missLine{}) {
			t.Errorf("%+v: %+v", c.p, got)
		}
		errHas(t, err, "닫힌 집합 "+c.n.Kind, c.p.text)
	}
}
