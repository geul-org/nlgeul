//ff:func feature=parse type=reader control=sequence
//ff:what missLineOf — one line of the misses table read: the written form (no space, tab or line break, not begun with #) and its reading split into pieces (readingPieces); a reading of more than one piece is kept and not put in as a candidate; a reading of one piece must be marked with the written form and is read by pieceMiss
package parse

import (
	"errors"
	"fmt"
	"strings"
)

func missLineOf(wrong, reading string) (missLine, error) {
	if wrong == "" || strings.ContainsAny(wrong, " \t\n\r") || strings.HasPrefix(wrong, "#") {
		return missLine{}, errors.New("틀린 꼴은 빈칸·탭·줄바꿈 없이 적고 #으로 시작하지 않는다")
	}
	pieces, err := readingPieces(reading)
	if err != nil {
		return missLine{}, err
	}
	m := missLine{wrong: wrong, pieces: len(pieces)}
	if len(pieces) > 1 {
		m.why = "조각 여럿인 해석은 후보로 끼우지 않는다"
		return m, nil
	}
	if p := pieces[0]; !p.marked || p.wrote != wrong {
		return missLine{}, fmt.Errorf("조각 하나인 해석은 이름표 뒤에 %s%s:%s를 적는다", typoSign, typoName, wrong)
	}
	return pieceMiss(m, pieces[0])
}
