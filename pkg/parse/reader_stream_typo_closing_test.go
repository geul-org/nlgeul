//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what TestReaderStreamTypoClosing — end to end with the word table of testdata: each closing the misses table gives as written wrong is read as the right closing with the letters it is written with kept (할께, 주께 with the final ㄹ left out, 먹을께, 갈껄, 할찌, 할쑤록, 할려면, 먹을려고, 갈려고, 했읍니다, 있슴, 좋구만, 학생이예요, 거에요, 들을께), the right closing's stem kept apart from the stem under a final consonant (갈려고 next to the 려고 after 갈); a closing the right form cannot follow (예쁠려고 after an adjective, 책께 with no final ㄹ and no vowel before 께) is not read with a stem of the table, nor a verb stem written wrong
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamTypoClosing(t *testing.T) {
	r, err := New(Options{Words: "testdata/words-typo.tsv", Misses: missesFile})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		sentence string
		has      []string
		lacks    []string
	}{
		{"할께", []string{"\n하[ko:열쇠:동사]+(ㄹ)게[ko:맺음:ㄹ게,오타정정:ㄹ께]\t성립 0.67"}, nil},
		{"할께요", []string{"\n하[ko:열쇠:동사]+(ㄹ)게[ko:맺음:ㄹ게,오타정정:ㄹ께]+요[ko:보조사:요]\t"}, nil},
		{"먹을께", []string{"\n먹[ko:열쇠:동사]+을게[ko:맺음:을게,오타정정:을께]\t"}, nil},
		{"들을께", []string{"\n듣[ko:열쇠:동사]+을게[ko:맺음:을게,오타정정:을께]\t"}, nil},
		{"갈껄", []string{"\n가[ko:열쇠:동사]+(ㄹ)걸[ko:맺음:ㄹ걸,오타정정:ㄹ껄]\t"}, nil},
		{"할찌", []string{"\n하[ko:열쇠:동사]+(ㄹ)지[ko:맺음:ㄹ지,오타정정:ㄹ찌]\t"}, nil},
		{"할쑤록", []string{"\n하[ko:열쇠:동사]+(ㄹ)수록[ko:맺음:ㄹ수록,오타정정:ㄹ쑤록]\t"}, nil},
		{"할려면", []string{"\n하[ko:열쇠:동사]+려면[ko:맺음:려면,오타정정:ㄹ려면]\t"}, nil},
		{"먹을려고", []string{"\n먹[ko:열쇠:동사]+으려고[ko:맺음:으려고,오타정정:을려고]\t"}, nil},
		{"갈려고", []string{"\n가[ko:열쇠:동사]+려고[ko:맺음:려고,오타정정:ㄹ려고]\t"}, []string{"  갈[ko:열쇠:동사]+려고[맺음:려고,오타정정"}},
		{"했읍니다", []string{"\n하[ko:열쇠:동사]+(였)[ko:선어말:ㅆ]+습니다[ko:맺음:습니다,오타정정:읍니다]\t"}, nil},
		{"있슴", []string{"\n있[ko:보조 용언:있]+음[ko:이름:음,오타정정:슴]\t", "\n있슴[ko:추정:체언]\t성립 0.41"}, nil},
		{"좋구만", []string{"\n좋[ko:열쇠:형용사]+구먼[ko:맺음:구먼,오타정정:구만]\t"}, nil},
		{"학생이예요", []string{"\n학생[ko:열쇠:체언]+이[ko:서술격:이]+에요[ko:맺음:에요,오타정정:예요]\t"}, nil},
		{"거에요", []string{"\n거[ko:의존명사:거]+예요[ko:맺음:예요,오타정정:에요]\t"}, nil},
		{"책께", nil, []string{"오타정정"}},
		{"해 주께", []string{"\n주[ko:보조 용언:주]+(ㄹ)게[ko:맺음:ㄹ게,오타정정:께]\t"}, nil},
		{"예쁠려고", nil, []string{"예쁘[ko:열쇠:형용사]+려고"}},
		{"맞기", nil, []string{"오타정정"}},
	}
	for _, c := range cases {
		got := scoredText(r, c.sentence)
		for _, want := range c.has {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %q in\n%s", c.sentence, want, got)
			}
		}
		for _, no := range c.lacks {
			if strings.Contains(got, no) {
				t.Errorf("%s: %q in\n%s", c.sentence, no, got)
			}
		}
	}
}
