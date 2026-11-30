//ff:func feature=parse type=helper control=sequence
//ff:what String — a candidate printed as its label: the system of the grammar it belongs to, its kind and its form, a colon between each (ko:주격:가, :기호:마침표 for one of no system: systems); a name the table of systems does not hold is printed as the rules know it (kindForm), and the empty name as nothing
package parse

// This is the one place that puts the system into a printed name: the
// rules, the graphs and the tables read names without it (kindForm).
func (n Name) String() string {
	system, ok := systems.of(n)
	if !ok {
		return n.kindForm()
	}
	return system + ":" + n.kindForm()
}
