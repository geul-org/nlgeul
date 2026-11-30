//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamDegreeEach — end to end with the word table of testdata, the suffix 씩 is read after the particle of degree 만큼 (학교+만큼+씩), with a particle or the copula after it too (학교+만큼+씩+은, 학교+만큼+씩+이+다), and after another suffix as before (학교+들+씩); not after another comparing particle (학교+보다+씩)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamDegreeEach(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"학교만큼씩 높다": "\n학교[ko:열쇠:체언]+만큼[ko:부사격:만큼]+씩[ko:접미:씩]\n",
		"학교만큼씩은":   "\n학교[ko:열쇠:체언]+만큼[ko:부사격:만큼]+씩[ko:접미:씩]+은[ko:보조사:은]\n",
		"학교만큼씩이다":  "\n학교[ko:열쇠:체언]+만큼[ko:부사격:만큼]+씩[ko:접미:씩]+이[ko:서술격:이]+다[ko:맺음:다]\n",
		"학교들씩 높다":  "\n학교[ko:열쇠:체언]+들[ko:접미:들]+씩[ko:접미:씩]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	if got := streamText(r, "학교보다씩 높다"); strings.Contains(got, "보다[ko:부사격:보다]+씩") {
		t.Errorf("씩 after another comparing particle\n%s", got)
	}
}
