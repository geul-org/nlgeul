//ff:func feature=parse type=helper control=sequence
//ff:what numberHead — the letter at the front of a number's letters that is a sign at a number's front (headSigns: -, $) or the prefix 제 (orderHead); the empty string when the letters begin with neither or are empty
package parse

func numberHead(text string) string {
	r := []rune(text)
	if len(r) == 0 {
		return ""
	}
	if _, ok := headSigns[r[0]]; ok || r[0] == orderHead {
		return string(r[0])
	}
	return ""
}
