//ff:func feature=parse type=helper control=sequence
//ff:what dateStopped — does a word end in a date written with full stops that holds its last full stop: its last part is a stem named a date (dateName) whose letters end in a full stop (2005.3.1., 2013.10.), with no marker after it
package parse

import "strings"

func dateStopped(parts []Part) bool {
	if len(parts) == 0 {
		return false
	}
	last := parts[len(parts)-1]
	return last.Stem && last.Name == nameOf(dateName) && strings.HasSuffix(last.Text, ".")
}
