//ff:func feature=parse type=reader control=selection
//ff:what pieceMiss — a line of one piece by the kind of its label: 열쇠 is a stem of the word table (keyMiss), the kind of a closed set a stem of that set (closedMiss), a closing's kind (맺음, 꾸밈, 이름) a closing of the tables (closingMiss); a piece of any other kind is kept and not put in as a candidate
package parse

import "strings"

func pieceMiss(m missLine, p readPiece) (missLine, error) {
	_, kindForm, _ := strings.Cut(p.name, ":")
	n := nameOf(kindForm)
	switch {
	case n.Kind == keyKind:
		return keyMiss(m, p, n.Form)
	case closedKinds[n.Kind] != 0:
		return closedMiss(m, p, n)
	case isClosingKind(n.Kind):
		return closingMiss(m, p, kindForm)
	}
	m.why = "줄기(열쇠·닫힌 집합)도 맺음도 아닌 조각은 후보로 끼우지 않는다"
	return m, nil
}
