//ff:func feature=parse type=helper control=sequence
//ff:what of — the system of a name: that of its kind and form, else that of its kind when the kind is open and the name has a form; false when the table holds neither (the empty name, a kind alone)
package parse

func (s systemSet) of(n Name) (string, bool) {
	if system, ok := s.pairs[n]; ok {
		return system, true
	}
	if n.Form == "" {
		return "", false
	}
	system, ok := s.open[n.Kind]
	return system, ok
}
