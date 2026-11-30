//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestSuffixRowOf — a line of the table of suffixes whose place is after a nominal is read into a particle named 접미:<form>, in the place of a suffix in chains (조사 없음: of a suffix that ends its word), with what must stand before it, and bears the marks its two last columns tell (두 음절 이상, 읽음); a line of another place bears that place alone and must have - in its four last columns; the table held in the program gives 률 after a final consonant other than ㄴ, 율 after a vowel or ㄴ, 당 after anything, 사 and 용 right after a number too, and 용, 제, 권 after two syllables or more; a form that is not whole Hangul syllables or is empty and a name outside the set of a column are errors that name the column
package parse

import (
	"slices"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestSuffixRowOf(t *testing.T) {
	r, err := suffixRowOf(rowFor("률", "체언 뒤", "ㄴ 아닌 받침 뒤", "조사 이어짐", "한 음절도", "읽지 않음"))
	if e := r.entry; err != nil || e.name != "접미:률" || e.form != "률" || e.class != classParticle || e.after != rule.AfterNotN || e.slot != rule.LinkSuffix || e.count != 0 || e.gate != nil || e.lead != 0 || r.marks != suffixNoun {
		t.Fatal(r, err)
	}
	r, err = suffixRowOf(rowFor("용", "체언 뒤", "-", "조사 없음", "두 음절 이상", "읽음"))
	if err != nil || r.entry.after != rule.AfterAny || r.entry.slot != rule.LinkLast || r.marks != suffixNoun|suffixLong|suffixNumber {
		t.Fatal(r, err)
	}
	r, err = suffixRowOf(rowFor("짜리", "수와 단위 뒤", "-", "-", "-", "-"))
	if err != nil || r.entry.name != "접미:짜리" || r.marks != suffixAfterUnit || r.entry.slot != 0 {
		t.Fatal(r, err)
	}
	r, err = suffixRowOf(rowFor("당", "수 없는 단위 뒤에도", "-", "-", "-", "-"))
	if err != nil || r.marks != suffixBare {
		t.Fatal(r, err)
	}
	held := map[string]int{}
	for _, s := range nounSuffixes {
		held[s.name] = s.after
	}
	if held["접미:률"] != rule.AfterNotN || held["접미:율"] != rule.AfterOpenN || held["접미:당"] != rule.AfterAny || len(held) != len(nounSuffixes) {
		t.Fatal("the table held in the program", nounSuffixes)
	}
	if !slices.Contains(numberSuffixes, "사") || !slices.Contains(numberSuffixes, "용") || slices.Contains(numberSuffixes, "률") {
		t.Fatal("the table held in the program: right after a number", numberSuffixes)
	}
	if !slices.Contains(longSuffixes, "용") || !slices.Contains(longSuffixes, "제") || !slices.Contains(longSuffixes, "권") || slices.Contains(longSuffixes, "별") {
		t.Fatal("the table held in the program: two syllables or more", longSuffixes)
	}
	if !slices.Equal(unitSuffixes, []string{"짜리", "가량", "대", "당"}) || !slices.Equal(bareSuffixes, []string{"당"}) {
		t.Fatal("the table held in the program: after a unit", unitSuffixes, bareSuffixes)
	}
	for _, c := range []struct {
		row   []string
		parts []string
	}{
		{[]string{"a", "체언 뒤", "-", "조사 이어짐", "한 음절도", "읽지 않음"}, []string{"1번째 칸(꼴)", "한글 음절"}},
		{[]string{"ㄴ률", "체언 뒤", "-", "조사 이어짐", "한 음절도", "읽지 않음"}, []string{"1번째 칸(꼴)", "한글 음절로만"}},
		{[]string{"", "체언 뒤", "-", "조사 이어짐", "한 음절도", "읽지 않음"}, []string{"1번째 칸(꼴)", "한글 음절로만"}},
		{[]string{"률", "용언 뒤", "-", "조사 이어짐", "한 음절도", "읽지 않음"}, []string{"2번째 칸", "쓸 수 있는 이름", "수와 단위 뒤"}},
		{[]string{"률", "체언 뒤", "ㄴ 뒤", "조사 이어짐", "한 음절도", "읽지 않음"}, []string{"3번째 칸", "쓸 수 있는 이름", "ㄴ 아닌 받침 뒤"}},
		{[]string{"당", "체언 뒤", "-", "조사", "한 음절도", "읽지 않음"}, []string{"4번째 칸", "쓸 수 있는 이름", "조사 없음"}},
		{[]string{"당", "체언 뒤", "-", "조사 없음", "-", "읽지 않음"}, []string{"5번째 칸", "쓸 수 있는 이름", "두 음절 이상"}},
		{[]string{"당", "체언 뒤", "-", "조사 없음", "한 음절도", "-"}, []string{"6번째 칸", "쓸 수 있는 이름", "읽지 않음"}},
		{[]string{"짜리", "수와 단위 뒤", "-", "조사 없음", "-", "-"}, []string{"4번째 칸", "-를 적는다"}},
	} {
		_, err := suffixRowOf(rowFor(c.row...))
		errHas(t, err, c.parts...)
	}
}
