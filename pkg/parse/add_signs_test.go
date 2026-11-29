//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestAddSigns — each named sign gets a graph for each of its candidates in the order they are printed; the full stop's graphs are the closing candidates of the stops; 35 candidates in all (the ideographic comma 、 as 쉼표 and the minus sign − as 빼기 among them; the ellipsis …, the middle dot variants ‧ ․ •, the slash, the dashes ― —, the full-width comma ， and plus ＋, the backslash, the box-drawing line ─ as 줄표 and the hyphen as 줄표 and 빼기 among them), one graph more, 줄임표 for a run of middle dots, which every middle dot takes after its 가운뎃점, and one for each sign with no name that is read apart between letters (the equals sign: a candidate with no name), and one kept apart from these for the hyphen cut out between two amounts (ix.joints: 붙임:-); a sign the tables of special letters name by its shape (㈎, ⓐ) has no graph here (addForms)
package parse

import (
	"reflect"
	"testing"
)

func TestAddSigns(t *testing.T) {
	ix := &index{}
	ix.addDots()
	graphs := ix.graphs
	ix.addSigns()
	if ix.graphs-graphs != 38 || len(ix.marks) != len(signOrderNamed)+1+len([]rune(bareApart)) {
		t.Fatal(ix.graphs-graphs, len(ix.marks))
	}
	if len(ix.marks['.']) != 2 || ix.marks['.'][0].name != "기호:마침표" || ix.marks['.'][1].name != "기호:줄임표" {
		t.Fatal("the full stop", ix.marks['.'])
	}
	if got := entryNames(ix.joints['-']); len(ix.joints) != 1 || !reflect.DeepEqual(got, []string{jointName}) {
		t.Fatal("the hyphen cut out between two amounts", got)
	}
	for sign, want := range map[rune][]string{',': {"기호:쉼표"}, '#': {"제목", "기호:샵", "기호:태그"}, '@': {"기호:골뱅이", "기호:명칭"}, '~': {"기호:물결표"}, '∼': {"기호:물결표"}, '～': {"기호:물결표"}, '〜': {"기호:물결표"}, '…': {"기호:줄임표"}, '·': {"기호:가운뎃점", "기호:줄임표"}, '‧': {"기호:가운뎃점", "기호:줄임표"}, '․': {"기호:가운뎃점", "기호:줄임표"}, '•': {"기호:가운뎃점", "기호:줄임표"}, '/': {"기호:빗금"}, '―': {"기호:줄표"}, '—': {"기호:줄표"}, '─': {"기호:줄표"}, '-': {"기호:줄표", "기호:빼기"}, '+': {"기호:더하기", "기호:연결"}, '＋': {"기호:더하기", "기호:연결"}, '\\': {bareSignName}, '=': {""}, '㈎': nil, 'ⓐ': nil} {
		if got := entryNames(ix.marks[sign]); !reflect.DeepEqual(got, want) {
			t.Errorf("%c: %q, want %q", sign, got, want)
		}
	}
}
