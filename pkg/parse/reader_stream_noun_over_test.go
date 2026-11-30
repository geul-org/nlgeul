//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamNounOver — 여 (more than) is read after a nominal of the word table with no number written onto it (두 달여: 달[열쇠:체언]+여[접미:여]), with a particle after it too; not where the nominal and 여 are a word of the table (기여), and not with no word table; after a number and its unit it is read as before (3달여 with no table)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamNounOver(t *testing.T) {
	with := streamReader(t, "words-number-inside.tsv")
	without := streamReader(t, "")
	cases := []struct {
		sentence, has string
		over          bool
	}{
		{"두 달여 만에", "달[열쇠:체언]+여[접미:여]\n", true},
		{"두 달여를 걸렸다", "달[열쇠:체언]+여[접미:여]+를[목적격:를]\n", true},
		{"그대여", "\n그대[열쇠:체언]+여[접미:여]\n", true},
		{"기여", "\n기여[열쇠:체언]\n", false},
	}
	for _, c := range cases {
		all := streamText(with, c.sentence)
		if !strings.Contains(all, c.has) || strings.Contains(all, "[접미:여]") != c.over {
			t.Errorf("%s: want %q, 접미:여 %v in\n%s", c.sentence, c.has, c.over, all)
		}
		if bare := streamText(without, c.sentence); strings.Contains(bare, "[접미:여]") {
			t.Errorf("%s: 접미:여 read with no word table:\n%s", c.sentence, bare)
		}
	}
	if all := streamText(without, "5분여"); !strings.Contains(all, "5[수:십진]+분[단위:분]+여[접미:여]") {
		t.Fatal("after a number and its unit", all)
	}
}
