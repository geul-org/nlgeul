//ff:func feature=parse type=helper control=sequence
//ff:what slotHeaded — does tail t begin with a slot (었, 겠, 시, 였: a piece named 선어말:…); false for a tail of no pieces
package parse

import "strings"

func slotHeaded(t tail) bool {
	return len(t.pieces) > 0 && strings.HasPrefix(t.pieces[0].names, slotLabel)
}
