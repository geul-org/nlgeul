//ff:func feature=parse type=reader control=sequence
//ff:what TestGuessInside — a stem holds a run cut by a guess whole when it begins at the run's beginning or before it and ends at the run's end or after it; a stem that begins inside the run or ends before its end holds none; each such run is counted; a wide run that is no guess (a unit of the table) and a guessed run whose digits are no atom that begins with the run (joined onto a number before them) are not counted
package parse

import "testing"

func TestGuessInside(t *testing.T) {
	sc := &scan{
		wide:  map[int]int{2: 6, 8: 12, 14: 18, 22: 26},
		guess: map[int]int{6: 4, 12: 10, 26: 24},
		atoms: map[int]atom{2: {end: 4, num: true}, 8: {end: 10, num: true}, 14: {end: 16, num: true}, 20: {end: 24, num: true}},
	}
	if sc.guessInside(2, 6) != 1 || sc.guessInside(0, 7) != 1 || sc.guessInside(0, 12) != 2 || sc.guessInside(0, 30) != 2 {
		t.Fatal(sc.guessInside(2, 6), sc.guessInside(0, 7), sc.guessInside(0, 12), sc.guessInside(0, 30))
	}
	if sc.guessInside(4, 6) != 0 || sc.guessInside(0, 5) != 0 || sc.guessInside(0, 4) != 0 || sc.guessInside(6, 7) != 0 {
		t.Fatal("a run that is not whole in the stem")
	}
	if sc.guessInside(14, 18) != 0 || sc.guessInside(20, 26) != 0 {
		t.Fatal("a unit of the table, a number joined before the run")
	}
	if (&scan{}).guessInside(0, 9) != 0 {
		t.Fatal("no guess")
	}
}
