//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestChangedNoh — a stem that ends in 놓 gives the form without its ㅎ (놓 → 노, 내놓 → 내노), whatever its irregular type; a stem that ends in another syllable with ㅎ and no ㅎ type gives none (좋)
package parse

import (
	"fmt"
	"testing"
)

func TestChangedNoh(t *testing.T) {
	cases := map[string]string{
		fmt.Sprint(changed("놓", 0)):  fmt.Sprint([]alt{{"노", irrNoh}}),
		fmt.Sprint(changed("내놓", 0)): fmt.Sprint([]alt{{"내노", irrNoh}}),
		fmt.Sprint(changed("좋", 0)):  fmt.Sprint([]alt(nil)),
	}
	for got, want := range cases {
		if got != want {
			t.Fatal(got, want)
		}
	}
	if irrHeads[irrNoh] != headAdn || clippedKinds&irrNoh == 0 || clippedKinds&irrSeu != 0 {
		t.Fatal("read before the modifying ㄴ only, and marked as a form the standard does not take", irrHeads[irrNoh])
	}
}
