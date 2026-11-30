//ff:func feature=parse type=reader control=sequence
//ff:what parseWord — one line of a word table: the key, its kind, its irregular type (0 for none, or one this layer does not read) and its count, four tab-separated columns (a word written wrong is not a line of the word table: the misses table holds it)
package parse

import (
	"errors"
	"strconv"
	"strings"
)

func parseWord(line string) (string, int, int, int, error) {
	cols := strings.Split(line, "\t")
	if len(cols) != 4 || cols[0] == "" {
		return "", 0, 0, 0, errors.New("칸 넷(검색 키, 갈래, 불규칙 유형, 횟수)이 탭으로 나뉘어 있어야 한다(틀린 표기는 낱말 표가 아니라 오표기 표에 적는다)")
	}
	count, err := strconv.Atoi(cols[3])
	if err != nil || count < 0 {
		return "", 0, 0, 0, errors.New("횟수가 수가 아니다")
	}
	kind, ok := partKinds[cols[1]]
	if !ok {
		kind = kindInterjection
	}
	return cols[0], kind, typeIrr[cols[2]], count, nil
}
