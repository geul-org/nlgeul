//ff:func feature=parse type=helper control=sequence
//ff:what TestPlainBranch — a candidate with the determiner 한 named by its closed set comes back changed, that part named 열쇠:관형사 and every other part and value as it was, and the candidate given keeps its own name; a candidate with no such part comes back as it is, not changed
package parse

import "testing"

func TestPlainBranch(t *testing.T) {
	br := Branch{Verdict: 0.9, Pref: -3, Words: []Eojeol{{End: 1, Parts: []Part{{Text: "한", Name: Name{"관형사", "한"}, Stem: true}}}, {End: 3, Parts: []Part{{Text: "사람", Name: Name{"열쇠", "체언"}, Stem: true}, {Text: "이", Name: Name{"주격", "이"}}}}}}
	got, changed := plainBranch(br)
	if !changed || got.String() != "한[ko:열쇠:관형사] 사람[ko:열쇠:체언]+이[ko:주격:이]" || got.Verdict != 0.9 || got.Pref != -3 || got.Words[1].End != 3 || !got.Words[0].Parts[0].Stem {
		t.Fatal(got, changed)
	}
	if br.String() != "한[관형사:한] 사람[ko:열쇠:체언]+이[ko:주격:이]" {
		t.Fatal("the candidate given was changed", br)
	}
	other := Branch{Words: []Eojeol{{Parts: []Part{{Text: "그", Name: Name{"관형사", "그"}, Stem: true}}}}}
	if same, changed := plainBranch(other); changed || same.String() != "그[ko:관형사:그]" {
		t.Fatal(same, changed)
	}
	path := Branch{Words: []Eojeol{{Parts: []Part{{Text: "a/b", Name: Name{"열", "경로"}, Stem: true}, {Text: "를", Name: Name{"목적격", "를"}}}}}}
	if got, changed := plainBranch(path); !changed || got.String() != "a/b[:열:URI]+를[ko:목적격:를]" || path.Words[0].Parts[0].Name.Form != "경로" {
		t.Fatal("a path is sent up as a URI, the candidate itself left as it was", got)
	}
}
