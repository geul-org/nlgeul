//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestKeyMiss — a piece of 열쇠 whose kind is one of kindLabel's (체언, 동사, 전치사) makes the line a stem's, with the piece's letters as the right form and that kind, the written form and the count of pieces kept; a kind of no label (명사), a hidden letter or no letters is an error that names 열쇠 and leaves the line empty
package parse

import "testing"

func TestKeyMiss(t *testing.T) {
	m := missLine{wrong: "해모글로빈", pieces: 1}
	p := readPiece{text: "헤모글로빈", name: "ko:열쇠:체언", wrote: "해모글로빈", marked: true}
	got, err := keyMiss(m, p, "체언")
	if err != nil || got != (missLine{wrong: "해모글로빈", pieces: 1, stem: true, right: "헤모글로빈", kind: kindNominal}) {
		t.Fatal(got, err)
	}
	if got, err = keyMiss(missLine{wrong: "맞기", pieces: 1}, readPiece{text: "맡기", name: "ko:열쇠:동사"}, "동사"); err != nil || !got.stem || got.right != "맡기" || got.kind != kindVerb {
		t.Fatal(got, err)
	}
	if got, err = keyMiss(missLine{wrong: "off", pieces: 1}, readPiece{text: "of", name: "en:열쇠:전치사"}, "전치사"); err != nil || got.kind != kindPreposition || got.closing {
		t.Fatal(got, err)
	}
	for label, piece := range map[string]readPiece{
		"명사": {text: "헤모글로빈", name: "ko:열쇠:명사"},
		"체언": {hidden: "ㄹ", text: "헤모글로빈", name: "ko:열쇠:체언"},
		"동사": {hidden: "ㄹ", name: "ko:열쇠:동사"},
	} {
		got, err := keyMiss(m, piece, label)
		if got != (missLine{}) {
			t.Errorf("%s: %+v", label, got)
		}
		errHas(t, err, "열쇠의 무엇은 줄기의 갈래", piece.name)
	}
	if got, err = keyMiss(m, readPiece{name: "ko:열쇠:체언"}, "체언"); err == nil || got.stem {
		t.Fatal("no letters", got, err)
	}
}
