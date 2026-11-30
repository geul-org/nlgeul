//ff:func feature=parse type=helper control=sequence
//ff:what TestNumberWord — a number word: a number stem with no part after it, or greater numbers and the approximation 여 (접미:여) only; not one with a unit, a particle or another suffix (접미:대) after it, nor a stem that is no number
package parse

import "testing"

func TestNumberWord(t *testing.T) {
	if !numberWord(spacingWord("세/수")) || !numberWord(spacingWord("3/수", "억/수:한글십진")) || !numberWord(spacingWord("10/수", "여/접미:여")) {
		t.Fatal("a number")
	}
	if numberWord(spacingWord("3/수", "개/단위:개")) || numberWord(spacingWord("3/수", "를/목적격:를")) || numberWord(spacingWord("30/수", "대/접미:대")) || numberWord(spacingWord("씨/열쇠:체언")) {
		t.Fatal("not a number")
	}
}
