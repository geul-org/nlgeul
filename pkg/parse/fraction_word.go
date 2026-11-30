//ff:func feature=parse type=reader control=sequence
//ff:what fractionWord — a word whose stem is two numbers joined by a slash (its first part, a stem named fractionKind with no form) with that part as three: the number before the slash, the word's stem; the slash, named as a slash that stands alone (slashName); the number after it (1[:수:십진]+/[:기호:빗금]+3[:수:십진]), each number named as it is where it stands alone (sideNumberName); the parts after the stem follow as they are (5[:수:십진]+/[:기호:빗금]+12[:수:십진]+%[ko:단위:퍼센트]); any other word, and a stem whose letters are no two numbers and one slash, is given back as it is
package parse

func fractionWord(w Eojeol) Eojeol {
	if len(w.Parts) == 0 || !w.Parts[0].Stem || w.Parts[0].Name != (Name{Kind: fractionKind}) {
		return w
	}
	left, right, ok := fractionSides(w.Parts[0].Text)
	if !ok {
		return w
	}
	parts := []Part{
		{Text: left, Name: sideNumberName(left), Stem: true},
		{Text: "/", Name: nameOf(slashName)},
		{Text: right, Name: sideNumberName(right)},
	}
	w.Parts = append(parts, w.Parts[1:]...)
	return w
}
