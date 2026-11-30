//ff:func feature=parse type=helper control=sequence
//ff:what TestSameRuns — signs are cut where the sign changes, each stretch as where it starts and ends; one sign is one stretch; commas and semicolons in a row are stretches one by one (oneSigns); nothing gives nothing
package parse

import (
	"reflect"
	"testing"
)

func TestSameRuns(t *testing.T) {
	if got := sameRuns([]rune("?!!..-")); !reflect.DeepEqual(got, [][2]int{{0, 1}, {1, 3}, {3, 5}, {5, 6}}) {
		t.Fatal(got)
	}
	if got := sameRuns([]rune("...")); !reflect.DeepEqual(got, [][2]int{{0, 3}}) {
		t.Fatal(got)
	}
	if got := sameRuns([]rune(",,;;..")); !reflect.DeepEqual(got, [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 6}}) {
		t.Fatal("commas and semicolons in a row are read one by one", got)
	}
	if got := sameRuns(nil); got != nil {
		t.Fatal(got)
	}
}
