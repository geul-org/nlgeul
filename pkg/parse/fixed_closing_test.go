//ff:func feature=parse type=reader control=sequence
//ff:what TestFixedClosing — 아냐 is 아니 and the closing 야 written whole, a predicate tail (with and without a word table); before a particle it is not read (아냐요, 아냐는)
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestFixedClosing(t *testing.T) {
	got := scanOf("아냐").fixed(2, -1, "")
	if len(got) != 1 || got[0].start != 2 || got[0].only != "아냐" || got[0].shown != "아니" || got[0].label != "줄임:아냐" || got[0].pieces[0].text != "야" || got[0].pieces[0].names != "맺음:야" || got[0].pieces[0].tail != rule.TailPred {
		t.Fatal(got)
	}
	if got = scanOf("아냐요").fixed(2, rule.LinkYo, ""); len(got) != 0 {
		t.Fatal("요 after the closing 야", got)
	}
	if got = scanOf("아냐는").fixed(2, rule.LinkTopic, ""); len(got) != 0 {
		t.Fatal("a particle after the closing 야", got)
	}
	ix, err := newIndex(Options{Words: "testdata/words-spoken-forms.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	sc := &scan{ix: ix, s: []rune("아냐")}
	sc.prepare()
	if got = sc.fixed(2, -1, ""); len(got) != 1 || got[0].shown != "아니" || got[0].pieces[0].names != "맺음:야" {
		t.Fatal("with a word table", got)
	}
}
