//ff:func feature=parse type=reader control=sequence
//ff:what keyMiss — a line whose piece is a stem of the word table (열쇠:<kind>): the kind must be one of kindLabel's and the piece must show its right form with nothing hidden; the line is a stem's, with that right form and kind
package parse

import "fmt"

func keyMiss(m missLine, p readPiece, label string) (missLine, error) {
	kind, ok := kindNamed(label)
	if !ok || p.hidden != "" || p.text == "" {
		return missLine{}, fmt.Errorf("%s의 무엇은 줄기의 갈래(체언, 동사, 형용사, 부사, 관형사, 감탄사, 전치사, 접속사)이고 조각에는 바른 꼴을 적는다: %q", keyKind, p.name)
	}
	m.stem, m.right, m.kind = true, p.text, kind
	return m, nil
}
