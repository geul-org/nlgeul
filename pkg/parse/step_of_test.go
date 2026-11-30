//ff:func feature=parse type=reader control=sequence
//ff:what TestStepOf — a name bound by hyphens read as its pieces is valued as its runs are (piecesPref); the word from b to end that tail t makes as the stem is read: the stem and the pieces as parts with their names, hidden letters and written forms; the least verdict (a stem that does not stand has the new word's); the preference of the stem and the pieces, or the tail's weight; whether it ends in a modifying closing, is a determiner, or ends in the linking closing; an auxiliary verb's stem printed with its name
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestStepOf(t *testing.T) {
	sc := wordsScan("열어두는어떤", layerCost)
	verb := stemCandidate{kindCandidate{kindVerb, "열쇠:동사", 1}, "열", ""}
	to := tail{start: 3, pieces: []piece{{"는", "꾸밈:는", 0.8, -1, rule.TailVerb, false, ""}}}
	e := sc.stepOf(2, 4, to, verb)
	if e.sig != "열[ko:열쇠:동사]+는[ko:꾸밈:는]" || e.end != 4 || e.kind != kindVerb || e.verdict != 0.8 || !e.adn || e.det || e.conn || e.word.End != 4 || len(e.word.Parts) != 2 || !e.word.Parts[0].Stem {
		t.Fatal(e)
	}
	aux := stemCandidate{kindCandidate{kindVerb, "보조 용언:두", 1}, "두", ""}
	if e = sc.stepOf(2, 4, to, aux); e.sig != "두[ko:보조 용언:두]+는[ko:꾸밈:는]" {
		t.Fatal("an auxiliary verb's stem after a boundary, before a predicate tail", e)
	}
	case_ := tail{start: 3, pieces: []piece{{"를", "목적격:를", 1, -1, rule.TailCase, false, ""}}}
	other := stemCandidate{kindCandidate{kindVerb, "열쇠:동사", 1}, "열", ""}
	free := stemCandidate{kindCandidate{0, "", 0}, "곰", ""}
	if e = sc.stepOf(2, 4, to, free); e.verdict != sc.unlisted(2, 4, "곰", to) || e.verdict == 0.8 || e.word.Parts[0].Name != (Name{"추정", "용언"}) || e.word.Parts[0].Text != "곰" {
		t.Fatal("a stem that does not stand has the guessed name and the new word's verdict", e)
	}
	wrote := stemCandidate{kindCandidate{kindNominal, "열쇠:체언", 1}, "역할", "역활"}
	if e = sc.stepOf(0, 2, tail{start: 2}, wrote); e.word.Parts[0].Written != "역활" || e.word.Parts[0].Name != (Name{"열쇠", "체언"}) || e.adn || e.det {
		t.Fatal(e)
	}
	hidden := tail{start: 2, pieces: []piece{{"(아)", "맺음:어(합침)", 1, 0, rule.TailPred, true, "어"}}}
	if e = sc.stepOf(0, 2, hidden, other); e.word.Parts[1].Hidden != "아" || e.word.Parts[1].Text != "" || !e.word.Parts[1].Unseen || e.word.Parts[1].Written != "어" || !e.conn {
		t.Fatal("a piece fused into the stem, a closing that links", e.word.Parts)
	}
	det := stemCandidate{kindCandidate{kindDeterminer, "관형사:어떤", 1}, "어떤", ""}
	if e = sc.stepOf(4, 6, tail{start: 6}, det); !e.det || e.adn || e.conn {
		t.Fatal("a determiner", e)
	}
	if e = sc.stepOf(4, 6, case_, det); e.det {
		t.Fatal("a determiner with a piece after it is no determiner", e)
	}
	behind := stemCandidate{kindCandidate{kindBehind, numName, 0.4}, "열", ""}
	if e = sc.stepOf(0, 1, tail{start: 1}, behind); e.kind != 0 || e.verdict != 0.4 || e.word.Parts[0].Name != (Name{"수", "한글십진"}) || e.pref != sc.ix.behindPref("열", 1)-costPiece || e.pref > sc.stepOf(0, 1, tail{start: 1}, other).pref {
		t.Fatal("a candidate that stands behind the words of the word table", e)
	}
	unseen := stemCandidate{kindCandidate{kindBehind, numName, 0.9}, "곰", ""}
	if e = sc.stepOf(2, 4, to, unseen); e.verdict != sc.unlisted(2, 4, "곰", to) || e.verdict >= 0.9 {
		t.Fatal("a candidate that stands behind, of letters the word table lacks, stands no higher than their new word", e)
	}
	as := tail{start: 3, as: numName, weight: -1.5, pieces: []piece{{"명", "단위:명", 1, -1, 0, false, ""}}}
	if e = sc.stepOf(0, 4, as, other); e.pref != -1.5-costPiece+(-1) {
		t.Fatal("a tail with its own weight", e.pref)
	}
	pieces := stemCandidate{kindCandidate{0, boundPiecesKind, 0.9}, "foo-35", ""}
	if e = sc.stepOf(0, 6, tail{start: 6}, pieces); e.pref != sc.ix.piecesPref("foo-35")-sc.ix.structure(0, nil) || e.verdict != 0.9 || e.word.Parts[0].Name != (Name{Kind: boundPiecesKind}) {
		t.Fatal("a name bound by hyphens read as its pieces is valued as its runs are", e)
	}
}
