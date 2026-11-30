//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamPrefix — end to end with a small made-up word table: a prefix of the table of prefixes written at the head of a unit onto a nominal or a predicate's stem of the word table is read as a part named 접두:<form> before the stem and comes first (개귀엽다, 왕짜증, 비업무적, 재조달한다), before a predicate's stem of one syllable too for a prefix that takes it (개좋아), and the noun of the same letters stays a candidate (개[ko:열쇠:체언]); 갑 and 을 written onto a number are the prefix of that number, with the unit and the suffix 증 after it (갑제9호증의, 을9호증), and written apart they are the noun; where the prefix and the word together are a word of the table (재검토) the whole word stays first and the prefix reading is a candidate behind it; no prefix is read after another word of the unit (진짜개귀엽다), before a word no table lists (개뚜루다), before a nominal of one syllable (개꿀) or, for a prefix that takes none, a predicate's stem of one syllable (비좋다), before a particle (갑은), nor with no word table
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamPrefix(t *testing.T) {
	with, err := New(Options{Words: "testdata/words-affix.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	without, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		sentence, first string
		prefix          bool
	}{
		{"개귀엽다", "개[ko:접두:개]+귀엽[ko:열쇠:형용사]+다[ko:맺음:다]", true},
		{"개좋아", "개[ko:접두:개]+좋[ko:열쇠:형용사]+아[ko:맺음:아]", true},
		{"왕짜증", "왕[ko:접두:왕]+짜증[ko:열쇠:체언]", true},
		{"비업무적 높다", "비[ko:접두:비]+업무적[ko:열쇠:체언]", true},
		{"재조달한다", "재[ko:접두:재]+조달하[ko:열쇠:동사]+(ㄴ)다[ko:맺음:ㄴ다]", true},
		{"갑제9호증의 기재", "갑[ko:접두:갑]+제9[ko:차례:십진]+호[ko:단위:호]+증[ko:접미:증]+의[ko:관형격:의]", true},
		{"을9호증", "을[ko:접두:을]+9[:수:십진]+호[ko:단위:호]+증[ko:접미:증]", true},
		{"갑제9", "갑[ko:접두:갑]+제9[ko:차례:십진]", true},
		{"갑 제9호증", "갑[ko:열쇠:체언]", false},
		{"재검토를 높다", "재검토[ko:열쇠:체언]+를[ko:목적격:를]", true},
		{"갑은 높다", "갑[ko:열쇠:체언]+은[ko:보조사:은]", false},
		{"진짜개귀엽다", "", false},
		{"개뚜루다", "", false},
		{"개꿀 높다", "", false},
		{"비좋다", "", false},
	} {
		first := "\n" + strings.Join(bestLines(with, c.sentence), "\n") + "\n"
		if c.first != "" && !strings.Contains(first, "\n"+c.first+"\n") {
			t.Errorf("%s: %q is not first in\n%s", c.sentence, c.first, first)
		}
		if all := streamText(with, c.sentence); strings.Contains(all, "[ko:접두:") != c.prefix {
			t.Errorf("%s: a prefix read %v, want %v\n%s", c.sentence, !c.prefix, c.prefix, all)
		}
		if bare := streamText(without, c.sentence); strings.Contains(bare, "[ko:접두:") {
			t.Errorf("%s: a prefix read with no word table:\n%s", c.sentence, bare)
		}
	}
	if !netHas(with, "개귀엽다", "개[ko:열쇠:체언]") {
		t.Error("개귀엽다: the noun 개 is no candidate")
	}
}
