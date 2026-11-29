//ff:func feature=parse type=reader control=sequence
//ff:what TestLoadSigns — the candidates of a sign are listed in the order of their lines, each named with its kind and what it is in that kind (the kind alone when the table leaves the second out); a sign of more than one letter is an error
package parse

import (
	"strings"
	"testing"

	"github.com/geul-org/nlgeul/pkg/data"
)

func TestLoadSigns(t *testing.T) {
	got, err := loadSigns([]data.Row{rowFor(",", "기호", "쉼표"), rowFor("?", "기호", "물음표"), rowFor(",", "기호", "반점"), rowFor("#", "제목", noForm)})
	if err != nil || len(got) != 3 || strings.Join(got[','], ",") != "기호:쉼표,기호:반점" || got['?'][0] != "기호:물음표" || got['#'][0] != "제목" {
		t.Fatal(got, err)
	}
	_, err = loadSigns([]data.Row{rowFor(",,", "기호", "쉼표")})
	errHas(t, err, "1번째 칸(꼴)", "글자 하나가 아니다")
}
