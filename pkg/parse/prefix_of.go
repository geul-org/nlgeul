//ff:func feature=parse type=reader control=sequence
//ff:what prefixOf — one prefix from a line of the table of prefixes: its form (whole Hangul syllables), what it takes after it (a word of the word table or a number) and, for one that takes a word, whether it takes a predicate's stem of one syllable; the third column of a prefix that takes a number is -
package parse

import "github.com/geul-org/nlgeul/pkg/data"

func prefixOf(row data.Row) (prefix, error) {
	lead, form, err := FormOf(row, 0)
	if err != nil {
		return prefix{}, err
	}
	if lead != 0 || form == "" {
		return prefix{}, row.Errf(0, "접두의 꼴은 한글 음절로만 적는다")
	}
	takes, err := row.Pick(1, prefixTakes)
	if err != nil {
		return prefix{}, err
	}
	if takes == prefixNumber && row.Cells[2] != "-" {
		return prefix{}, row.Errf(2, "수 앞 접두의 줄은 이 칸에 -를 적는다")
	}
	if takes == prefixNumber {
		return prefix{form: form, takes: takes}, nil
	}
	short, err := row.Pick(2, prefixShorts)
	return prefix{form: form, takes: takes, short: short != 0}, err
}
