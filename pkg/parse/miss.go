//ff:type feature=parse type=model
//ff:what Miss — one line of the misses table as a reader takes it: how many pieces its reading has, whether the reader puts the reading in as a candidate (one piece that is a stem of a kind or of a closed set, or a closing of the tables), and why not when it does not
package parse

// Why is "" when Read is true.
type Miss struct {
	Pieces int
	Read   bool
	Why    string
}
