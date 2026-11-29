//ff:func feature=parse type=helper control=sequence
//ff:what TestSlotHeaded — a tail whose first piece is a slot is slot-headed; one that begins with a closing, or has no piece, is not
package parse

import "testing"

func TestSlotHeaded(t *testing.T) {
	if !slotHeaded(tail{pieces: []piece{{names: "선어말:었"}, {names: "맺음:다"}}}) {
		t.Fatal("a slot first")
	}
	if slotHeaded(tail{pieces: []piece{{names: "맺음:다"}}}) || slotHeaded(tail{}) {
		t.Fatal("a closing first, or no piece")
	}
}
