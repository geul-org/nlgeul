//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamCaseNumber — end to end with no word table: a court case number is one word of three pieces, the year and the serial number each a number and the mark named 사건 (2004[:수:십진]+다[ko:사건:다]+25123[:수:십진], 97도2836 before a comma, a mark of two syllables in 2007가단25609, a mark of the prosecution in 67형53722), a unit and particles after it follow in the same word (2008회합9 with 호 and 로), a sign of a pair before it and after it is a contest of its own, and numbers that only look so stay numbers (17만2000, 2020년3월, 11의2, the branch of an article 31조의4, a fraction 3000분의7), as a number, its unit and a number do (11초92, 10시30)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamCaseNumber(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ sentence, first string }{
		{"대법원 2004다25123 판결", "2004[:수:십진]+다[ko:사건:다]+25123[:수:십진]"},
		{"대법원 97도2836, 판결", "97[:수:십진]+도[ko:사건:도]+2836[:수:십진]"},
		{"법원 2007가단25609 사건", "2007[:수:십진]+가단[ko:사건:가단]+25609[:수:십진]"},
		{"검찰청 67형53722호 기록", "67[:수:십진]+형[ko:사건:형]+53722[:수:십진]+호[ko:단위:호]"},
		{"판결(2004다25123)에서", "2004[:수:십진]+다[ko:사건:다]+25123[:수:십진]"},
		{"서울 2008회합9호로 신청", "2008[:수:십진]+회합[ko:사건:회합]+9[:수:십진]+호[ko:단위:호]+로[ko:부사격:로]"},
		{"인구 17만2000", "17[:수:십진]+만[ko:수:한글십진] 2000[:수:십진]"},
		{"2020년3월 시작", "2020[:수:십진]+년[ko:단위:년] 3[:수:십진]+월[ko:단위:월]"},
		{"별표 11의2", "11[:수:십진]+의[ko:관형격:의] 2[:수:십진]"},
		{"법 31조의4 참조", "31[:수:십진]+조[ko:단위:조]+의[ko:관형격:의] 4[:수:십진]"},
		{"전체의 3000분의7 이상", "3000[:수:십진]+분[ko:단위:분]+의[ko:관형격:의] 7[:수:십진]"},
		{"기록 11초92로 우승", "11[:수:십진]+초[ko:단위:초] 92[:수:십진]+로[ko:부사격:로]"},
		{"오전 10시30에 출발", "10[:수:십진]+시[ko:단위:시] 30[:수:십진]+에[ko:부사격:에]"},
	}
	for _, c := range cases {
		first := "\n" + strings.Join(bestLines(r, c.sentence), "\n") + "\n"
		if !strings.Contains(first, "\n"+c.first+"\n") {
			t.Errorf("%s: %q is not first in\n%s", c.sentence, c.first, first)
		}
	}
}
