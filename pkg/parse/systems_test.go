//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestSystems — every name the tables of the program give a part as it is printed has its system in the table of systems (systemNamesTold): the letters of the tables of special letters, the units, the named signs (a sign named with no form is an open kind: the heading), the heads of numbers, the names of numbers, the letters of a vehicle's registration number, the family names, and the names the code gives; a name added to one of those tables with no row in the table of systems is printed with no system and fails here
package parse

import "testing"

func TestSystems(t *testing.T) {
	names := systemNamesTold()
	if len(names) < 900 {
		t.Fatal(len(names))
	}
	for _, s := range names {
		n := nameOf(s)
		if got := n.String(); got == n.kindForm() {
			t.Errorf("%s has no system: printed %q", s, got)
		}
	}
	for _, s := range signNamesFlat() {
		n := nameOf(s)
		_, open := systems.open[n.Kind]
		if n.Form == "" && !open {
			t.Errorf("sign %s with no form is no open kind", s)
		}
	}
	if _, ok := systems.open[headingName]; !ok {
		t.Error("the heading is no open kind")
	}
}
