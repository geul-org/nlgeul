//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamPaths — the readings of a path that the letters alone do not settle, as the stream sends them: the Hangul after a path's last slash is its name first, and the path cut at the slash with a word after it and the new word of the whole letters stay behind; a particle on a directory's slash stays first before the name reading (so do a contracted particle and the copula with a closing fused into it, and the path is not cut from them as from a word); a path with no head and one slash whose name holds Hangul joined by a sign is a path first; a path's head alone is a path and a slash alone the sign; a hidden name with a slash is a path and a name with the extension bat a file name; two names joined by one slash keep the reading with no name, and are also read as two words with the slash a sign between them; the readings that were there stay (words set side by side by a slash, a path with a particle, a path's name joined by a hyphen, a directory's slash), and a slash before a word is the sign 빗금 and the word first, with the new word of the whole letters behind
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamPaths(t *testing.T) {
	r := streamReader(t, "words.tsv")
	for _, c := range []struct {
		in, first string
		has, not  []string
	}{
		{"~/work/notes/회의록 본다", "~/work/notes/회의록[:열:URI]", []string{"\n~/work/notes/[:열:URI] 회의록[ko:추정:체언]\n", "\n~/work/notes/회의록[ko:추정:체언]\n"}, nil},
		{"~/work/notes/결과는 좋다", "~/work/notes/결과는[:열:URI]", []string{"\n~/work/notes/[:열:URI] 결과[ko:열쇠:체언]+는[ko:보조사:는]\n", "\n~/work/notes/결과[ko:추정:체언]+는[ko:보조사:는]\n"}, nil},
		{"~/work/notes/에 둔다", "~/work/notes/[:열:URI]+에[ko:부사격:에]", []string{"\n~/work/notes/에[:열:URI]\n", "\n~/work/notes/에[ko:추정:체언]\n"}, nil},
		{"~/work/notes/에겐 없다", "~/work/notes/[:열:URI]+에겐[ko:부사격:에겐]", []string{"\n~/work/notes/에겐[:열:URI]\n"}, []string{"[:열:URI] 에겐[ko:추정:체언]"}},
		{"~/work/notes/인 것", "~/work/notes/[:열:URI]+이[ko:서술격:이]+(ㄴ)[ko:꾸밈:ㄴ]", []string{"\n~/work/notes/인[:열:URI]\n"}, nil},
		{"../창고/토지 본다", "../창고/토지[:열:URI]", []string{"\n../창고/[:열:URI] 토지[ko:추정:체언]\n"}, nil},
		{"notes/회의-결과 본다", "notes/회의-결과[:열:URI]", []string{"\nnotes/회의-결과[ko:추정:체언]\n"}, nil},
		{"notes/memo-결과 본다", "notes/memo-결과[:열:URI]", []string{"\nnotes/memo-결과[ko:추정:체언]\n"}, nil},
		{"docs/계약서_양식 본다", "docs/계약서_양식[:열:URI]", []string{"\ndocs/계약서_양식[ko:추정:체언]\n"}, nil},
		{"notes/회의-v2를 본다", "notes/회의-v2[:열:URI]+를[ko:목적격:를]", []string{"\nnotes/회의-v2[ko:추정:체언]+를[ko:목적격:를]\n"}, nil},
		{"~/ 아래에 둔다", "~/[:열:URI]", nil, []string{"[:기호:빗금]"}},
		{"./ 와 ../ 를 본다", "./[:열:URI]", []string{"\n../[:열:URI]\n"}, []string{"[:기호:빗금]"}},
		{"/ 를 쓴다", "/[:기호:빗금]", nil, []string{"[:열:URI]"}},
		{".cache/db를 지운다", ".cache/db[:열:URI]+를[ko:목적격:를]", []string{"\n.cache/db[ko:추정:체언]+를[ko:목적격:를]\n"}, nil},
		{"run.bat 연다", "run.bat[:열:URI]", nil, nil},
		{"ab/cd를 연다", "ab/cd[:열:URI]+를[ko:목적격:를]", []string{"\nab/cd[ko:추정:체언]+를[ko:목적격:를]\n", "\nab[:열:영숫자] /[:기호:빗금] cd[:열:영숫자]+를[ko:목적격:를]\n"}, nil},
		{"입력/출력을 본다", "입력/출력[:대비:/]+을[ko:목적격:을]", []string{"\n입력[ko:열쇠:체언] /[:기호:빗금] 출력[ko:열쇠:체언]+을[ko:목적격:을]\n"}, []string{"[:열:URI]"}},
		{"~/a/b를 본다", "~/a/b[:열:URI]+를[ko:목적격:를]", nil, []string{"b를[:열:URI]"}},
		{"~/a/b-가격표 본다", "~/a/b-가격표[:열:URI]", nil, nil},
		{"pkg/parser/ 를 본다", "pkg/parser/[:열:URI]", nil, nil},
		{"files/ 를 본다", "files[:열:영숫자]", []string{"\n/[:기호:빗금]\n"}, []string{"[:열:URI]"}},
		{"/창고 본다", "/[:기호:빗금] 창[ko:추정:용언]+고[ko:맺음:고]", []string{"\n/[:기호:빗금] 창고[ko:추정:체언]\n", "\n/창고[ko:추정:체언]\n"}, []string{"[:열:URI]"}},
		{"TV/라디오 광고", "TV/라디오[ko:추정:체언]", nil, []string{"[:열:URI]"}},
	} {
		lines := streamLines(r, c.in)
		if len(lines) == 0 || lines[0] != c.first {
			t.Errorf("%s: first %q", c.in, lines)
		}
		checkLines(t, c.in, "\n"+strings.Join(lines, "\n")+"\n", c.has, c.not)
	}
}
