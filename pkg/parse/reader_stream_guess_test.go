//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what TestReaderStreamGuess — letters no table lists right after a number are read as a guessed unit (추정:단위) behind the run read as a whole (열:영숫자), with the verdict of a new word; particles, the copula, 째, 여 and a suffix are read after it as after a unit; a comma or a point inside the number belongs to the number; a unit of the table is named by the table and is no guess; a run tied to another by a sign that joins two numbers or two names, a hexadecimal number and letters longer than a unit of the table are not guessed
package parse

import "testing"

func TestReaderStreamGuess(t *testing.T) {
	bare, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	words, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		sentence string
		has      []string
		lacks    []string
	}{
		{"1688zz", []string{"\n1688zz[:열:영숫자]\t성립 0.60 선호 -4.87", "\n1688[:수:십진]+zz[ko:추정:단위]\t성립 0.41"}, nil},
		{"1,688zz", []string{"\n1,688[:수:십진]+zz[ko:추정:단위]\t성립 0.41"}, []string{"쉼표"}},
		{"3.5zz", []string{"\n3.5[:수:십진]+zz[ko:추정:단위]\t성립 0.41"}, nil},
		{"7zz째", []string{"\n7[:수:십진]+zz[ko:추정:단위]+째[ko:차례:째]\t"}, nil},
		{"7zz당", []string{"\n7[:수:십진]+zz[ko:추정:단위]+당[ko:접미:당]\t"}, nil},
		{"64GB", []string{"\n64[:수:십진]+GB[:단위:기가바이트]\t성립 1.00"}, []string{"추정:단위"}},
		{"3~5zz", nil, []string{"추정:단위"}},
		{"120/73zz", nil, []string{"추정:단위"}},
		{"F-35zz", nil, []string{"추정:단위"}},
		{"7zz-3", nil, []string{"추정:단위"}},
		{"0xFF", nil, []string{"추정:단위"}},
		{"7zzzzz", nil, []string{"추정:단위"}},
		{"zz7", nil, []string{"추정:단위"}},
	}
	for _, r := range []*Reader{bare, words} {
		for _, c := range cases {
			checkLines(t, c.sentence, scoredText(r, c.sentence), c.has, c.lacks)
		}
	}
	for _, c := range []struct {
		sentence string
		has      []string
	}{
		{"1688zz를", []string{"\n1688[:수:십진]+zz[ko:추정:단위]+를[ko:목적격:를]\t성립 0.41"}},
		{"7zz이다", []string{"\n7[:수:십진]+zz[ko:추정:단위]+이[ko:서술격:이]+다[ko:맺음:다]\t"}},
		{"7zz여", []string{"\n7[:수:십진]+zz[ko:추정:단위]+여[ko:접미:여]\t"}},
		{"7foo", nil},
	} {
		text := scoredText(words, c.sentence)
		lacks := []string(nil)
		if c.has == nil {
			lacks = []string{"추정:단위"}
		}
		checkLines(t, c.sentence, text, c.has, lacks)
	}
}
