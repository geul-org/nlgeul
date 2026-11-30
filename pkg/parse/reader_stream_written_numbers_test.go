//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what TestReaderStreamWrittenNumbers — numbers that are no run of digits, end to end with a word table: each case gives candidates of a made-up sentence in the order they are read, and what must not be read; a number its word tells (a unit, digits or a bracket written onto it) comes first, and where nothing in the word tells a number, the number or the unit written apart is a candidate behind the word of the word table
package parse

import "testing"

func TestReaderStreamWrittenNumbers(t *testing.T) {
	r := streamReader(t, "words-written-numbers.tsv")
	cases := []struct {
		sentence string
		order    []string
		lacks    []string
	}{
		{"칠팔년을", []string{"칠[ko:수:한글십진]+팔[ko:수:한글십진]+년[ko:단위:년]+을[ko:목적격:을]", "칠팔년을[ko:추정:체언]"}, nil},
		{"이삼십명", []string{"이[ko:수:한글십진]+삼십[ko:수:한글십진]+명[ko:단위:명]", "이삼십명[ko:추정:체언]"}, nil},
		{"육칠 명", []string{"육칠[ko:열쇠:체언]", "육[ko:수:한글십진]+칠[ko:수:한글십진]", "명[ko:열쇠:체언]", "명[ko:단위:명]"}, nil},
		{"사십 년", []string{"사십[ko:열쇠:체언]", "사십[ko:수:한글십진]", "년[ko:열쇠:체언]", "년[ko:단위:년]"}, nil},
		{"오 년을", []string{"오[ko:열쇠:체언]", "오[ko:수:한글십진]", "년[ko:열쇠:체언]+을[ko:목적격:을]"}, []string{"년[ko:단위:년]+을"}},
		{"사십을", []string{"사십[ko:열쇠:체언]+을[ko:목적격:을]"}, []string{"사십[ko:수:한글십진]+을"}},
		{"자", []string{"자[ko:열쇠:감탄사]", "자[ko:단위:자]"}, nil},
		{"자", []string{"자[ko:열쇠:체언]", "자[ko:단위:자]"}, nil},
		{"천500억", []string{"천[ko:수:한글십진]", "천[ko:열쇠:체언]", "500[:수:십진]+억[ko:수:한글십진]"}, nil},
		{"천6백여", []string{"천[ko:수:한글십진]", "천[ko:열쇠:체언]", "6[:수:십진]+백[ko:수:한글십진]+여[ko:접미:여]"}, nil},
		{"천", []string{"천[ko:열쇠:체언]", "천[ko:수:한글십진]"}, nil},
		{"만19세", []string{"만[ko:열쇠:관형사]", "만[ko:수:한글십진]", "19[:수:십진]+세[ko:단위:세]"}, nil},
		{"二三일", []string{"二三[:수:한자십진]+일[ko:단위:일]", "二三일[ko:추정:체언]"}, nil},
		{"十원은", []string{"十[:수:한자십진]+원[ko:단위:원]+은[ko:보조사:은]", "十원은[ko:추정:체언]"}, nil},
		{"三인", []string{"三[:수:한자십진]+인[ko:단위:인]", "三인[ko:추정:체언]"}, nil},
		{"十", []string{"十[:수:한자십진]", "十[ko:추정:체언]"}, nil},
		{"第一회", []string{"第一회[ko:추정:체언]"}, []string{"수:한자십진"}},
		{"Ⅱ", []string{"Ⅱ[:수:로마십진]"}, []string{"열:영숫자"}},
		{"Ⅰ의", []string{"Ⅰ[:수:로마십진]+의[ko:관형격:의]", "Ⅰ의[ko:추정:체언]"}, nil},
		{"ⅰ호는", []string{"ⅰ[:수:로마십진]+호[ko:단위:호]+는[ko:보조사:는]", "ⅰ호는[ko:추정:체언]"}, nil},
		{"제Ⅱ장", []string{"제Ⅱ[ko:차례:십진]+장[ko:단위:장]", "제Ⅱ[:수:로마십진]+장[ko:단위:장]", "제Ⅱ장[ko:추정:체언]"}, nil},
		{"XIV세", []string{"XIV[:수:로마십진]+세[ko:단위:세]", "XIV[:열:영숫자] 세[ko:열쇠:체언]"}, nil},
		{"제II장", []string{"제II[ko:차례:십진]+장[ko:단위:장]", "제II[:수:로마십진]+장[ko:단위:장]", "제[ko:열쇠:체언] II[ko:열쇠:체언]+장[ko:접미:장]"}, nil},
		{"크로뮴(III)", []string{"크로뮴[ko:열쇠:체언]", "([:열기:1]", "III[:수:로마십진]", "III[:열:영숫자]", ")[:닫기:1]"}, nil},
		{"크로뮴(II)", []string{"II[:수:로마십진]", "II[ko:열쇠:체언]"}, nil},
		{"크로뮴 (II)", []string{"II[ko:열쇠:체언]", "II[:수:로마십진]"}, nil},
		{"II", []string{"II[ko:열쇠:체언]", "II[:수:로마십진]"}, nil},
		{"XIV", []string{"XIV[:열:영숫자]", "XIV[:수:로마십진]"}, nil},
		{"V", []string{"V[:열:영숫자]", "V[:수:로마십진]"}, nil},
		{"V세", []string{"V[:열:영숫자]", "V[:수:로마십진]"}, []string{"V[:수:로마십진]+세"}},
		{"XX동", []string{"XX동[ko:추정:체언]", "XX[:열:영숫자] 동[ko:추정:체언]", "XX[:수:로마십진] 동[ko:추정:체언]"}, []string{"XX[:수:로마십진]+"}},
		{"CD", []string{"CD[:열:영숫자]"}, []string{"수:로마십진"}},
		{"two", []string{"two[:열:영숫자]", "two[en:수:영문십진]"}, nil},
		{"Seven", []string{"Seven[:열:영숫자]", "Seven[en:수:영문십진]"}, nil},
		{"twenty-one", []string{"twenty-one[:열:붙임]", "twenty-one[en:수:영문십진]"}, nil},
		{"one-on-one", []string{"one-on-one[:열:붙임]"}, []string{"수:영문십진"}},
	}
	for _, c := range cases {
		lines := streamLines(r, c.sentence)
		if !linesInOrder(lines, c.order) {
			t.Errorf("%q: not in the order %v\n%s", c.sentence, c.order, streamText(r, c.sentence))
		}
		checkLines(t, c.sentence, streamText(r, c.sentence), nil, c.lacks)
	}
}
