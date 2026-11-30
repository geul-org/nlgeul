//ff:func feature=parse type=helper control=sequence
//ff:what TestStopWordOf — a word of one full stop named 기호:마침표 is a full stop read as a word of its own; another mark, a word of two parts, and a dot with another name are not
package parse

import "testing"

func TestStopWordOf(t *testing.T) {
	if !stopWordOf(Eojeol{Parts: []Part{{Text: ".", Name: nameOf(stopName)}}}) {
		t.Fatal("a full stop")
	}
	if stopWordOf(Eojeol{Parts: []Part{{Text: ",", Name: nameOf("기호:쉼표")}}}) || stopWordOf(Eojeol{Parts: []Part{{Text: ".", Name: nameOf(stopName)}, {Text: "가"}}}) || stopWordOf(Eojeol{Parts: []Part{{Text: ".", Name: nameOf(ellipsisName)}}}) {
		t.Fatal("no full stop alone")
	}
}
