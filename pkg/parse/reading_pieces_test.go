//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReadingPieces — a reading of one piece, of two and of three joined by + gives its pieces in order (pieceOf); an empty reading, letters with no label, a + at the end, two pieces with no + or with two, a last piece with no label and a piece pieceOf refuses are errors that say which
package parse

import "testing"

func TestReadingPieces(t *testing.T) {
	one, err := readingPieces("헤모글로빈[ko:열쇠:체언,오타정정:해모글로빈]")
	if err != nil || len(one) != 1 || one[0] != (readPiece{"", "헤모글로빈", "ko:열쇠:체언", "해모글로빈", true}) {
		t.Fatal(one, err)
	}
	two, err := readingPieces("가[ko:열쇠:동사]+(ㄹ)게[ko:맺음:ㄹ게,오타정정:ㄹ께]")
	if err != nil || len(two) != 2 || two[0] != (readPiece{"", "가", "ko:열쇠:동사", "", false}) || two[1] != (readPiece{"ㄹ", "게", "ko:맺음:ㄹ게", "ㄹ께", true}) {
		t.Fatal(two, err)
	}
	three, err := readingPieces("하[ko:열쇠:동사]+(ㄹ)[ko:꾸밈:ㄹ]+거[ko:의존명사:거,오타정정:꺼]")
	if err != nil || len(three) != 3 || three[1].hidden != "ㄹ" || three[1].text != "" || three[2].text != "거" || three[2].wrote != "꺼" {
		t.Fatal(three, err)
	}
	bad := map[string]string{
		"":             "글자[이름표]",
		"거":            "글자[이름표]",
		"가[ko:열쇠:동사]+": "+ 하나로",
		"가[ko:열쇠:동사](ㄹ)게[ko:맺음:ㄹ게]":   "+ 하나로",
		"가[ko:열쇠:동사]++(ㄹ)게[ko:맺음:ㄹ게]": "글자[이름표]",
		"가[ko:열쇠:동사]+게":               "글자[이름표]",
		"가[en:열쇠:동사]":                 "체계",
		"가[ko:열쇠:동사]+()게[ko:맺음:ㄹ게]":   "되돌린 글자",
	}
	for s, part := range bad {
		got, err := readingPieces(s)
		if got != nil {
			t.Errorf("%q: %v", s, got)
		}
		errHas(t, err, part)
	}
}
