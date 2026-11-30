//ff:func feature=parse type=helper control=sequence
//ff:what TestPlainBranches — the candidates of a node come back with 한[관형사:한] named 한[ko:열쇠:관형사] and the word table's candidate that then prints the same left out, the others in their order; candidates with nothing to rename come back as they are (two that print the same among them too), and none from none
package parse

import "testing"

func TestPlainBranches(t *testing.T) {
	of := func(text, kind, form string, v float64) Branch {
		return Branch{Verdict: v, Words: []Eojeol{{Parts: []Part{{Text: text, Name: Name{kind, form}, Stem: true}}}}}
	}
	got := plainBranches([]Branch{of("한", "관형사", "한", 1), of("한", "열쇠", "관형사", 0.5), of("한", "수", "한글십진", 1), of("한", "열쇠", "체언", 0.6)})
	if len(got) != 3 || got[0].String() != "한[ko:열쇠:관형사]" || got[0].Verdict != 1 || got[1].String() != "한[ko:수:한글십진]" || got[2].String() != "한[ko:열쇠:체언]" {
		t.Fatal(got)
	}
	same := []Branch{of("그", "관형사", "그", 1), of("그", "관형사", "그", 0.5)}
	if got := plainBranches(same); len(got) != 2 || got[1].Verdict != 0.5 {
		t.Fatal("nothing to rename: as they are", got)
	}
	if got := plainBranches(nil); got != nil {
		t.Fatal(got)
	}
	uri := plainBranches([]Branch{of("a/b.txt", "열", "경로", 1), of("a/b.txt", "열", "파일명", 1), of("a/b.txt", "추정", "체언", 0.4)})
	if len(uri) != 2 || uri[0].String() != "a/b.txt[:열:URI]" || uri[1].String() != "a/b.txt[ko:추정:체언]" {
		t.Fatal("a path and a file's name of the same letters are one candidate", uri)
	}
}
