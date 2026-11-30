//ff:func feature=parse type=reader control=sequence
//ff:what closedMiss — a line whose piece is a word of a closed set (의존명사:거): the piece shows that word with nothing hidden and the set has it; the line is a stem's, with the word as its right form and the kind of the set
package parse

import (
	"fmt"
	"slices"
)

func closedMiss(m missLine, p readPiece, n Name) (missLine, error) {
	if n.Form != p.text || p.hidden != "" || !slices.Contains(ClosedWords()[n.Kind], p.text) {
		return missLine{}, fmt.Errorf("닫힌 집합 %s에 %q가 없거나 조각 글자가 이름표의 낱말과 다르다", n.Kind, p.text)
	}
	m.stem, m.right, m.kind = true, p.text, closedKinds[n.Kind]
	return m, nil
}
