//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamMidOrder — the prefix 제 and digits written right after a word are read as a number with that prefix (허리 제2, with a unit: 제2번), and the reading that ends the word in 제 with the digits a number of their own stays (경제 and 3)
package parse

import "testing"

func TestReaderStreamMidOrder(t *testing.T) {
	r := streamReader(t, "words-number-inside.tsv")
	cases := []struct {
		sentence string
		has      []string
	}{
		{"허리제2", []string{"\n허리[ko:열쇠:체언] 제2[ko:차례:십진]\n", "\n허리[ko:열쇠:체언] 제[ko:열쇠:체언] 2[:수:십진]\n"}},
		{"허리제2번뼈", []string{"\n허리[ko:열쇠:체언] 제2[ko:차례:십진]+번[ko:단위:번] 뼈[ko:열쇠:체언]\n"}},
		{"경제3부서", []string{"\n경제[ko:열쇠:체언] 3[:수:십진] 부서[ko:열쇠:체언]\n", "\n경[ko:열쇠:체언] 제3[ko:차례:십진] 부서[ko:열쇠:체언]\n"}},
	}
	for _, c := range cases {
		checkLines(t, c.sentence, streamText(r, c.sentence), c.has, nil)
	}
}
