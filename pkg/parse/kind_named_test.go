//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestKindNamed — each label of kindLabel gives its kind (체언 the nominal kind, 전치사 and 접속사 their own), and the kind's label is the one asked; a label of no kind (명사, a closed set's 의존명사, the empty one) gives false and 0
package parse

import "testing"

func TestKindNamed(t *testing.T) {
	want := map[string]int{
		"체언": kindNominal, "동사": kindVerb, "형용사": kindAdj, "부사": kindAdverb,
		"관형사": kindDeterminer, "감탄사": kindInterjection, "전치사": kindPreposition, "접속사": kindConjunction,
	}
	for label, kind := range want {
		if got, ok := kindNamed(label); !ok || got != kind || kindLabel[got] != label {
			t.Errorf("%s: %d %v", label, got, ok)
		}
	}
	if len(want) != len(kindOrder) {
		t.Fatal("every kind of kindOrder has a label asked", len(want), len(kindOrder))
	}
	for _, bad := range []string{"명사", "의존명사", ""} {
		if got, ok := kindNamed(bad); ok || got != 0 {
			t.Errorf("%q: %d %v", bad, got, ok)
		}
	}
}
