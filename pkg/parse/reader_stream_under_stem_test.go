//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamUnderStem — end to end with the word table of testdata: 를 and 는 put under a nominal's last syllable are read as the nominal and the particle written out (고양일 = 고양이+(를), 학굔 = 학교+(는)), also for a word written onto another (우리고양일); not where the letters are a word of the table (마신), where the stem is a predicate's stem as well (선), under a stem no table lists (뷁길), nor with no word table
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamUnderStem(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"고양일 먹다":   "\n고양이[ko:열쇠:체언]+(를)[ko:목적격:를]\n",
		"학굔 작다":    "\n학교[ko:열쇠:체언]+(는)[ko:보조사:는]\n",
		"우리고양일 먹다": "고양이[ko:열쇠:체언]+(를)[ko:목적격:를]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	for _, in := range []string{"마신 물", "선 고양이", "뷁길 먹다"} {
		if got := streamText(r, in); strings.Contains(got, "+(는)[ko:보조사:는]") || strings.Contains(got, "+(를)[ko:목적격:를]") {
			t.Errorf("%s: a particle under the stem\n%s", in, got)
		}
	}
	bare, _ := New(Options{})
	if got := streamText(bare, "고양일 먹다"); strings.Contains(got, "(를)[ko:목적격:를]") {
		t.Fatal("with no word table\n" + got)
	}
}
