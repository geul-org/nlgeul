//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestClosingMiss — a piece that is a closing of the tables, printed as the right closing is ((ㄹ)게, 습니다, 음), makes the line a closing's with the written form's syllables and lead (ㄹ께 under ㄹ, 께 and 읍니다 whole) and the right closing's name; a name the tables do not have, a piece printed otherwise (게 or (ㄴ)게 for (ㄹ)게) and a written form that begins with 어/아, is a lead alone or is not Hangul are errors that say which and leave the line empty
package parse

import "testing"

func TestClosingMiss(t *testing.T) {
	gel := readPiece{hidden: "ㄹ", text: "게", name: "ko:맺음:ㄹ게"}
	got, err := closingMiss(missLine{wrong: "ㄹ께", pieces: 1}, gel, "맺음:ㄹ게")
	if err != nil || got != (missLine{wrong: "ㄹ께", pieces: 1, closing: true, form: "께", lead: jongL, name: "맺음:ㄹ게"}) {
		t.Fatal(got, err)
	}
	if got, err = closingMiss(missLine{wrong: "께", pieces: 1}, gel, "맺음:ㄹ게"); err != nil || !got.closing || got.form != "께" || got.lead != 0 || got.stem {
		t.Fatal("the final consonant left out", got, err)
	}
	if got, err = closingMiss(missLine{wrong: "읍니다"}, readPiece{text: "습니다"}, "맺음:습니다"); err != nil || got.form != "읍니다" || got.lead != 0 || got.name != "맺음:습니다" {
		t.Fatal(got, err)
	}
	if got, err = closingMiss(missLine{wrong: "슴"}, readPiece{text: "음"}, "이름:음"); err != nil || got.form != "슴" || got.name != "이름:음" {
		t.Fatal("a nominal closing", got, err)
	}
	bad := []struct {
		wrong string
		p     readPiece
		name  string
		parts []string
	}{
		{"께", gel, "맺음:없음", []string{"맺음 표에 맺음:없음가 없다"}},
		{"께", readPiece{text: "게"}, "맺음:ㄹ게", []string{"맺음:ㄹ게는 (ㄹ)게로 찍는다", `"게"`}},
		{"께", readPiece{hidden: "ㄴ", text: "게"}, "맺음:ㄹ게", []string{"(ㄹ)게로 찍는다", `"(ㄴ)게"`}},
		{"어/아께", gel, "맺음:ㄹ게", []string{"틀린 맺음은", "어/아께"}},
		{"ㄹ", gel, "맺음:ㄹ게", []string{"틀린 맺음은"}},
		{"kke", gel, "맺음:ㄹ게", []string{"틀린 맺음은", "kke"}},
	}
	for _, c := range bad {
		got, err := closingMiss(missLine{wrong: c.wrong, pieces: 1}, c.p, c.name)
		if got != (missLine{}) {
			t.Errorf("%s: %+v", c.wrong, got)
		}
		errHas(t, err, c.parts...)
	}
}
