//ff:func feature=parse type=helper control=sequence
//ff:what String — a part printed: what the letters do not show in brackets, its letters, and its candidates in square brackets (with the form it is written in when that is wrong); a stem with no name (signs sent up as their letters) is printed bare
package parse

func (p Part) String() string {
	text := p.Text
	if p.Hidden != "" {
		text = "(" + p.Hidden + ")" + text
	}
	if p.Stem && p.Name == (Name{}) {
		return text
	}
	return text + "[" + corrected(p.Name.String(), p.Written) + "]"
}
