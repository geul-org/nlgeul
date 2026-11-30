//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamNumberLetter — a number, a full stop and a Latin word written with no space (7.Summary, 2.Apple은) are read in two ways of one stretch: the number, its full stop as a word of its own and the word after it, and the whole as one new word (kept, the next way); a dot after a run that is no number (v1.Intro), a dot a join holds (1.txt, 3.5, a.com) stay as they were read: one word, no other way
package parse

import "testing"

func TestReaderStreamNumberLetter(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ text, number, word, whole string }{
		{"7.Summary", "7[:수:십진]", "Summary[:열:영숫자]", "7.Summary[ko:추정:체언]"},
		{"2.Apple은", "2[:수:십진]", "Apple[:열:영숫자]+은[ko:보조사:은]", "2.Apple[ko:추정:체언]+은[ko:보조사:은]"},
	} {
		st := r.Stream(c.text)
		split, ok := st.Next()
		if !ok || len(split.Nodes) != 3 || split.Nodes[0].Contest.Branches[0].String() != c.number || split.Nodes[1].Contest.Branches[0].String() != ".[:기호:마침표]" || split.Nodes[2].Contest.Branches[0].String() != c.word {
			t.Fatalf("%q: %+v", c.text, split)
		}
		whole, ok := st.Again(split.Region)
		if !ok || len(whole.Nodes) != 1 || whole.Nodes[0].Contest.Branches[0].String() != c.whole {
			t.Fatalf("%q: the whole is the next way: %+v", c.text, whole)
		}
	}
	for _, c := range []struct{ text, first string }{
		{"v1.Intro", "v1.Intro[ko:추정:체언]"}, {"1.txt", "1.txt[:열:URI]"}, {"3.5", "3.5[:수:십진]"}, {"a.com", "a.com[:열:도메인]"},
	} {
		st := r.Stream(c.text)
		seg, ok := st.Next()
		if !ok || len(seg.Nodes) != 1 || seg.Nodes[0].Contest.Branches[0].String() != c.first {
			t.Fatalf("%q: %+v", c.text, seg)
		}
		if more, again := st.Again(seg.Region); again {
			t.Fatalf("%q: no other way: %+v", c.text, more)
		}
	}
}
