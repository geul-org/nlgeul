//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestMissLineOf — a line of one piece marked with its written form is a stem's (a noun of 열쇠, 꺼 the dependent noun 거) or a closing's (ㄹ께 and 께 for (ㄹ)게, 슴 for 음); a reading of two pieces and one of another kind are kept with why and put in as nothing; a written form that is empty, has a space, a tab or a line break or begins with #, a reading that is no piece, a piece not marked or marked with another form, and what the readers of the pieces refuse (a hidden letter on 열쇠, a word of no closed set, a name the closing tables lack, a closing printed otherwise, a closing written with 어/아, a wrong system, two marks, an empty ()) are errors that say which
package parse

import (
	"strings"
	"testing"
)

func TestMissLineOf(t *testing.T) {
	good := []struct {
		wrong, reading string
		want           missLine
	}{
		{"해모글로빈", "헤모글로빈[ko:열쇠:체언,오타정정:해모글로빈]", missLine{stem: true, right: "헤모글로빈", kind: kindNominal}},
		{"꺼", "거[ko:의존명사:거,오타정정:꺼]", missLine{stem: true, right: "거", kind: kindNominal}},
		{"ㄹ께", "(ㄹ)게[ko:맺음:ㄹ게,오타정정:ㄹ께]", missLine{closing: true, form: "께", lead: jongL, name: "맺음:ㄹ게"}},
		{"께", "(ㄹ)게[ko:맺음:ㄹ게,오타정정:께]", missLine{closing: true, form: "께", name: "맺음:ㄹ게"}},
		{"슴", "음[ko:이름:음,오타정정:슴]", missLine{closing: true, form: "슴", name: "이름:음"}},
	}
	for _, c := range good {
		c.want.wrong, c.want.pieces = c.wrong, 1
		if got, err := missLineOf(c.wrong, c.reading); err != nil || got != c.want {
			t.Errorf("%s: %+v %v", c.wrong, got, err)
		}
	}
	two, err := missLineOf("갈께", "가[ko:열쇠:동사]+(ㄹ)게[ko:맺음:ㄹ게,오타정정:ㄹ께]")
	if err != nil || two.pieces != 2 || two.stem || two.closing || two.wrong != "갈께" || !strings.Contains(two.why, "조각 여럿") {
		t.Fatal(two, err)
	}
	other, err := missLineOf("에", "의[ko:관형격:의,오타정정:에]")
	if err != nil || other.pieces != 1 || other.stem || other.closing || !strings.Contains(other.why, "맺음도 아닌") {
		t.Fatal(other, err)
	}
	bad := []struct{ wrong, reading, part string }{
		{"", "거[ko:의존명사:거,오타정정:]", "틀린 꼴"},
		{"꺼 거", "거[ko:의존명사:거,오타정정:꺼 거]", "틀린 꼴"},
		{"꺼\t", "거[ko:의존명사:거,오타정정:꺼]", "틀린 꼴"},
		{"꺼\n", "거[ko:의존명사:거,오타정정:꺼]", "틀린 꼴"},
		{"꺼\r", "거[ko:의존명사:거,오타정정:꺼]", "틀린 꼴"},
		{"#꺼", "거[ko:의존명사:거,오타정정:#꺼]", "틀린 꼴"},
		{"꺼", "거", "글자[이름표]"},
		{"꺼", "거[ko:의존명사:거]+", "+ 하나로"},
		{"꺼", "거[ko:의존명사:거]", "오타정정:꺼"},
		{"꺼", "거[ko:의존명사:거,오타정정:커]", "오타정정:꺼"},
		{"꺼", "(ㄹ)거[ko:열쇠:체언,오타정정:꺼]", "열쇠의 무엇은"},
		{"꺼", "고양이[ko:의존명사:고양이,오타정정:꺼]", "체계"},
		{"늰", "(ㄴ)단[ko:꾸밈:ㄴ단(ㄴ다는),오타정정:늰]", "맺음 표에 꾸밈:ㄴ단(ㄴ다는)가 없다"},
		{"께", "게[ko:맺음:ㄹ게,오타정정:께]", "(ㄹ)게로 찍는다"},
		{"어/아께", "(ㄹ)게[ko:맺음:ㄹ게,오타정정:어/아께]", "틀린 맺음은"},
		{"해모글로빈", "헤모글로빈[en:열쇠:체언,오타정정:해모글로빈]", "체계"},
		{"꺼", "거[ko:의존명사:거,오타정정:꺼,오타정정:꺼]", "덧붙임"},
		{"께", "()게[ko:맺음:ㄹ게,오타정정:께]", "되돌린 글자"},
	}
	for _, c := range bad {
		got, err := missLineOf(c.wrong, c.reading)
		if got != (missLine{}) {
			t.Errorf("%q: %+v", c.wrong, got)
		}
		errHas(t, err, c.part)
	}
}
