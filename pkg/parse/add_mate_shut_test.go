//ff:func feature=parse type=rule control=sequence
//ff:what TestAddMateShut — the graph of a quotation mark that closes a mark of another shape is put under the sign after its other graphs, as a closing candidate (닫기) marked as mate's with the sign after a colon in its name, and the graphs and edges are counted
package parse

import (
	"reflect"
	"testing"
)

func TestAddMateShut(t *testing.T) {
	ix := &index{pairs: map[rune][]*entry{}}
	ix.addPair('”', pairRows['”'], shutName)
	ix.addMateShut('”', pairRows['”'])
	ix.addMateShut('′', pairRows['′'])
	if got := entryNames(ix.pairs['”']); !reflect.DeepEqual(got, []string{"닫기:”", "닫기:”"}) {
		t.Fatal(got)
	}
	usual, mate := ix.pairs['”'][0], ix.pairs['”'][1]
	if usual.mate || !mate.mate || mate.form != shutName || mate.g == nil {
		t.Fatal(usual, mate)
	}
	if prime := ix.pairs['′']; len(prime) != 1 || prime[0].name != "닫기:′" || !prime[0].mate {
		t.Fatal(prime)
	}
	if ix.graphs != 3 || ix.edges != 2+2+4 {
		t.Fatal(ix.graphs, ix.edges)
	}
}
