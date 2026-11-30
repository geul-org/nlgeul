//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamOrderLetterDigit — a letter of the order before 목 is read as a number with a number written right after 목 too (제1호가목2): 가[ko:차례:한글]+목[ko:단위:목] and then 2
package parse

import "testing"

func TestReaderStreamOrderLetterDigit(t *testing.T) {
	r := streamReader(t, "words-order.tsv")
	for _, sentence := range []string{"제1호가목2", "제1호가목2)에 따른 금액"} {
		checkLines(t, sentence, streamText(r, sentence), []string{"제1[ko:차례:십진]+호[ko:단위:호] 가[ko:차례:한글]+목[ko:단위:목] 2[:수:십진]"}, nil)
	}
}
