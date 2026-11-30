//ff:func feature=parse type=reader control=sequence
//ff:what TestGuessedRuns — a run of digits and guessed letters is split in two, where its letters end kept with where they begin and the run as a whole kept as a wide run; the other runs stay as they are, and a unit with no such run keeps nothing
package parse

import (
	"reflect"
	"testing"
)

func TestGuessedRuns(t *testing.T) {
	ix, err := newIndex(Options{})
	if err != nil {
		t.Fatal(err)
	}
	sc := &scan{ix: ix, s: []rune("ab 1688zz 30"), wide: map[int]int{}}
	got := sc.guessedRuns(runsOf(sc.s))
	if !reflect.DeepEqual(got, [][2]int{{0, 2}, {3, 7}, {7, 9}, {10, 12}}) {
		t.Fatal(got)
	}
	if !reflect.DeepEqual(sc.guess, map[int]int{9: 7}) || !reflect.DeepEqual(sc.wide, map[int]int{3: 9}) {
		t.Fatal(sc.guess, sc.wide)
	}
	sc = &scan{ix: ix, s: []rune("ab 30"), wide: map[int]int{}}
	got = sc.guessedRuns(runsOf(sc.s))
	if !reflect.DeepEqual(got, [][2]int{{0, 2}, {3, 5}}) || sc.guess == nil || len(sc.guess) != 0 || len(sc.wide) != 0 {
		t.Fatal(got, sc.guess, sc.wide)
	}
}
