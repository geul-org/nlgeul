//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestPrefixKinds — what the graph of a prefix is told of the word after it: a prefix of numbers before a stem named as a number or an order is told a nominal, before a number written with a point or a word nothing; a prefix of words before a nominal or a predicate's stem of the word table (named 열쇠, the table has it in that kind) of two syllables is told that kind, and nothing before a number, a stem with another name (a closed-set word, a new word), a stem the table lacks or has in another kind only, or a stem of one syllable, unless the prefix takes short stems and the stem is a predicate's
package parse

import "testing"

func TestPrefixKinds(t *testing.T) {
	ix := wordsScan("개", layerCost).ix
	ix.lex["귀엽"], ix.lex["짜증"], ix.lex["좋"], ix.lex["꿀"] = word{kinds: kindAdj, count: 10}, word{kinds: kindNominal, count: 10}, word{kinds: kindAdj, count: 10}, word{kinds: kindNominal, count: 10}
	of := func(text, name string, kind int) step {
		return step{kind: kind, word: Eojeol{Parts: []Part{{Text: text, Stem: true, Name: nameOf(name)}}}}
	}
	talk, sino, gap := prefix{form: "개", takes: prefixWord, short: true}, prefix{form: "비", takes: prefixWord}, prefix{form: "갑", takes: prefixNumber}
	for _, c := range []struct {
		why  string
		p    prefix
		e    step
		want int
	}{
		{"a prefix of numbers before a number", gap, of("9", "수:십진", 0), kindNominal},
		{"a prefix of numbers before an order", gap, of("제9", orderNumName, 0), kindNominal},
		{"a prefix of numbers before a number written with a point", gap, of("3.5", decimalName, 0), 0},
		{"a prefix of numbers before a word", gap, of("짜증", "열쇠:체언", kindNominal), 0},
		{"a prefix of words before a nominal of the table", sino, of("짜증", "열쇠:체언", kindNominal), kindNominal},
		{"a prefix of words before an adjective's stem of the table", sino, of("귀엽", "열쇠:형용사", kindAdj), kindAdj},
		{"a prefix of words before a number", sino, of("9", "수:십진", 0), 0},
		{"a stem with a closed set's name", sino, of("짜증", "의존명사:짜증", kindNominal), 0},
		{"a new word", sino, of("뚜루", "추정:체언", 0), 0},
		{"a stem the table lacks", sino, of("뚜루", "열쇠:체언", kindNominal), 0},
		{"a stem the table has in another kind only", sino, of("짜증", "열쇠:동사", kindVerb), 0},
		{"a stem that stands as an adverb", sino, of("짜증", "열쇠:부사", kindAdverb), 0},
		{"a nominal of one syllable", talk, of("꿀", "열쇠:체언", kindNominal), 0},
		{"a predicate's stem of one syllable after a prefix that takes it", talk, of("좋", "열쇠:형용사", kindAdj), kindAdj},
		{"a predicate's stem of one syllable after a prefix that does not", sino, of("좋", "열쇠:형용사", kindAdj), 0},
	} {
		if got := ix.prefixKinds(c.p, c.e); got != c.want {
			t.Error(c.why, got, c.want)
		}
	}
}
