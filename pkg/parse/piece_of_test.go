//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestPieceOf — a piece gives what its letters do not show (in round brackets), its letters, its name with the system and, after 오타정정:, the form written (marked); a piece with no mark, with no letters but a hidden one, of the system en or of no system is read too; an empty or unclosed (), no [ or ], no letters at all, a bracket or + in the letters, a wrong system or none, two marks, a mark of another name or with no form is an error that says which
package parse

import "testing"

func TestPieceOf(t *testing.T) {
	good := map[string]readPiece{
		"헤모글로빈[ko:열쇠:체언,오타정정:해모글로빈]": {"", "헤모글로빈", "ko:열쇠:체언", "해모글로빈", true},
		"(ㄹ)게[ko:맺음:ㄹ게,오타정정:ㄹ께]":     {"ㄹ", "게", "ko:맺음:ㄹ게", "ㄹ께", true},
		"가[ko:열쇠:동사]":                {"", "가", "ko:열쇠:동사", "", false},
		"(ㅁ)[ko:이름:ㅁ]":               {"ㅁ", "", "ko:이름:ㅁ", "", false},
		"of[en:열쇠:전치사,오타정정:off]":     {"", "of", "en:열쇠:전치사", "off", true},
		".[:기호:마침표]":                 {"", ".", ":기호:마침표", "", false},
	}
	for s, want := range good {
		if got, err := pieceOf(s); err != nil || got != want {
			t.Errorf("%s: %+v %v", s, got, err)
		}
	}
	bad := map[string]string{
		"()게[ko:맺음:ㄹ게]":     "되돌린 글자",
		"(ㄹ게[ko:맺음:ㄹ게]":     "되돌린 글자",
		"게":                 "글자[이름표]",
		"게[ko:맺음:ㄹ게":        "글자[이름표]",
		"[ko:열쇠:체언]":        "글자[이름표]",
		"가+나[ko:열쇠:체언]":     "글자[이름표]",
		"(ㄹ)(ㄹ)게[ko:맺음:ㄹ게]": "글자[이름표]",
		"헤모글로빈[en:열쇠:체언,오타정정:해모글로빈]": "체계",
		"of[ko:열쇠:전치사]":              "체계",
		"헤모글로빈[열쇠:체언]":               "체계",
		"헤모글로빈[체언]":                  "체계",
		"거[ko:의존명사:거,오타정정:꺼,오타정정:커]": "덧붙임",
		"거[ko:의존명사:거,틀림:꺼]":          "덧붙임",
		"거[ko:의존명사:거,오타정정:]":         "덧붙임",
		"거[ko:의존명사:거,]":              "덧붙임",
	}
	for s, part := range bad {
		_, err := pieceOf(s)
		errHas(t, err, part)
	}
}
