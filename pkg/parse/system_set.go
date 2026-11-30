//ff:type feature=parse type=model
//ff:what systemSet — the system of the grammar each name belongs to as the table of systems gives it: by kind and form, and by kind alone for a kind whose forms are open (the depth of a sign of a pair, the number of # of a heading, the letters of a case number); "" is the system of a name that belongs to none (a sign, a number written in digits)
package parse

type systemSet struct {
	pairs map[Name]string
	open  map[string]string
}
