//ff:type feature=parse type=model
//ff:what readPiece — one piece of a reading as the misses table writes it: what the letters do not show (in brackets before them), its letters, its name (the label with its system) and, when the piece is marked as written wrong, the form it was written in
package parse

// name is the label without the mark (ko:열쇠:체언); wrote is what
// follows 오타정정: in the mark, and marked tells that the mark is there.
type readPiece struct {
	hidden string
	text   string
	name   string
	wrote  string
	marked bool
}
