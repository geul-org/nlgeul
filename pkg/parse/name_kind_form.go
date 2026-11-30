//ff:func feature=parse type=helper control=sequence
//ff:what kindForm — a candidate as the rules, the graphs and the tables know it: kind:form, or the kind alone when the form is empty (no system: String puts it in front when it prints the name)
package parse

func (n Name) kindForm() string {
	if n.Form == "" {
		return n.Kind
	}
	return n.Kind + ":" + n.Form
}
