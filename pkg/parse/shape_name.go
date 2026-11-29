//ff:func feature=parse type=helper control=sequence
//ff:what shapeName — the name of a part that prints a candidate the tables of special letters give a sign: the name as nameOf reads it; a heading, which such a sign is read as through the letter it writes (＃ writes #), is named with one sign (제목:1)
package parse

func shapeName(name string) Name {
	if name == headingName {
		return Name{Kind: headingName, Form: "1"}
	}
	return nameOf(name)
}
