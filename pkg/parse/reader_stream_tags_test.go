//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamTags — with no word table, # and @ are signs of their own: #태그 is 샵 or 태그, @홍길동에게 골뱅이 or 명칭; # 제목1 at the start of a line is 제목1 or 샵, ## 제목2 is 제목2 or the letters (##, ###, #### the same with their counts); a # in the middle of a line, alone, is 샵, ## there has no name, and C# has a # with no name
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamTags(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"#태그 @홍길동에게", []string{"#[:기호:샵]", "#[:기호:태그]", "태그", "@[:기호:골뱅이]", "@[:기호:명칭]", "홍길동에게"}},
		{"# 제목1", []string{"#[md:제목:1]", "#[:기호:샵]", "제목1"}},
		{"## 제목2", []string{"##[md:제목:2]", "##\t", "제목2"}},
		{"### 제목3", []string{"제목3"}},
		{"#### 제목4", []string{"제목4"}},
		{"### 셋째", []string{"###[md:제목:3]", "셋째"}},
		{"＃ 전각", []string{"＃[:전각:기호]", "＃[md:제목:1]", "＃[:기호:샵]", "전각"}},
		{"가 # 나", []string{"가", "#[:기호:샵]", "나"}},
		{"가 ## 나", []string{"가", "##", "나"}},
		{"C#", []string{"C[:열:영숫자]", "#"}},
	} {
		lines := scoredLines(r, c.in)
		if miss := missingLine(lines, c.want); miss != "" {
			t.Errorf("%q: no line starts with %q in order, in\n%s", c.in, miss, strings.Join(lines, "\n"))
		}
	}
}
