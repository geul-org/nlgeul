//ff:type feature=parse type=model
//ff:what Eojeol — one word of a candidate as it is sent up: its parts (the stem first, then the markers after it; a prefix written onto its head, named 접두:<form> and no stem, stands before the stem: 개+귀엽+다), where it ends in the unit (a token offset), and whether it is the candidate of a whole unit as markers alone, written apart from the word they belong to (로, 에서, 인데 after a space): such a word has no stem and attaches to the unit before
package parse

type Eojeol struct {
	Parts  []Part
	End    int
	Attach bool
}
