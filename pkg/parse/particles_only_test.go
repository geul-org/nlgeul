//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestParticlesOnly — a tail of case and auxiliary particles holds particles alone; a tail with a suffix, a closing or the copula, and a tail of no piece, do not
package parse

import "testing"

func TestParticlesOnly(t *testing.T) {
	if !particlesOnly(tail{pieces: []piece{{names: "부사격:에"}, {names: "보조사:는"}}}) {
		t.Fatal("particles")
	}
	for _, x := range []tail{{pieces: []piece{{names: "접미:이"}}}, {pieces: []piece{{names: "보조사:도"}, {names: "맺음:다"}}}, {pieces: []piece{{names: "서술격:이"}}}, {}} {
		if particlesOnly(x) {
			t.Fatal(x)
		}
	}
}
