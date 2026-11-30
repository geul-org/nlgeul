//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what systemNamesTold — the names the tables of the program give a part as it is printed (kind:form): the letters of the tables of special letters, the units, the signs named with a form, the heads of numbers, the names of numbers but the kind 수 alone, the letters of a vehicle's registration number, the family names, and the names the code gives (guesses, joints, orders, the backslash, the tag and the name of a sign, the region before a registration number)
package parse

func systemNamesTold() []string {
	var out []string
	for _, f := range formList {
		out = append(out, f.name())
	}
	for _, row := range unitRows {
		out = append(out, "단위:"+row.Cells[1])
	}
	for _, s := range signNamesFlat() {
		if nameOf(s).Form != "" {
			out = append(out, s)
		}
	}
	for _, s := range headShown {
		out = append(out, s)
	}
	for _, s := range numberNames {
		if s != numName {
			out = append(out, s)
		}
	}
	for _, l := range plateLetters {
		out = append(out, plateKind+":"+l)
	}
	for _, w := range surnameWords {
		out = append(out, "성:"+w)
	}
	return append(out, guessNounName, guessPredName, guessAdvName, guessUnitName, hyphenName, orderNumName, decimalName, rangeName, minusName, jointName, bareSignName, "기호:태그", "기호:명칭", regionName.kindForm())
}
