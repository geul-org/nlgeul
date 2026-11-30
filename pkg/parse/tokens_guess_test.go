//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestTokensGuess — a run cut in two by a guess counts as one token for a stem that holds the whole of it, as it did before the guess, and as its two parts for a stem that holds one of them; the same for a scan that was prepared and one that counts place by place; a run whose digits a comma joins onto a number before them is counted as the number and the letters
package parse

import "testing"

func TestTokensGuess(t *testing.T) {
	ready := scanOf("1688zz가")
	bare := &scan{s: ready.s, inside: ready.inside, guess: ready.guess, wide: ready.wide, atoms: ready.atoms}
	for _, sc := range []*scan{ready, bare} {
		if sc.tokens(0, 6) != 1 || sc.tokens(0, 7) != 2 || sc.tokens(0, 4) != 1 || sc.tokens(4, 6) != 1 || sc.tokens(4, 7) != 2 {
			t.Fatal(sc.tokens(0, 6), sc.tokens(0, 7), sc.tokens(0, 4), sc.tokens(4, 6), sc.tokens(4, 7))
		}
	}
	joined := scanOf("1,688zz")
	if joined.tokens(0, 7) != 2 || joined.tokens(0, 5) != 1 {
		t.Fatal("a number joined before the run", joined.tokens(0, 7), joined.tokens(0, 5))
	}
}
