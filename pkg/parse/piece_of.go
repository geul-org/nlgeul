//ff:func feature=parse type=reader control=sequence
//ff:what pieceOf — one piece of a reading: what the letters do not show in round brackets (if any), the letters, and in square brackets the label with its system (as a Name prints it) and at most one mark, 오타정정: and the form written; a piece with no letters at all, letters holding a bracket or a +, a label this layer does not print so (a name it does not have, or a wrong system) or another mark is an error
package parse

import (
	"fmt"
	"strings"
)

func pieceOf(s string) (readPiece, error) {
	var p readPiece
	if strings.HasPrefix(s, "(") {
		hidden, rest, ok := strings.Cut(s[1:], ")")
		if !ok || hidden == "" {
			return p, fmt.Errorf("되돌린 글자는 (글자)로 적는다: %q", s)
		}
		p.hidden, s = hidden, rest
	}
	text, label, ok := strings.Cut(s, "[")
	if !ok || !strings.HasSuffix(label, "]") || strings.ContainsAny(text, "()[]+") || text+p.hidden == "" {
		return p, fmt.Errorf("조각은 글자[이름표] 꼴로 적는다: %q", s)
	}
	p.text = text
	p.name, p.wrote, p.marked = strings.Cut(strings.TrimSuffix(label, "]"), typoSign)
	if _, kindForm, ok := strings.Cut(p.name, ":"); !ok || nameOf(kindForm).String() != p.name {
		return p, fmt.Errorf("이름표는 분석기가 찍는 이름을 체계:갈래:무엇으로 적는다(이 층에 없는 이름이거나 체계가 틀렸다): %q", p.name)
	}
	if p.marked && (!strings.HasPrefix(p.wrote, typoName+":") || len(p.wrote) == len(typoName)+1 || strings.Contains(p.wrote, typoSign)) {
		return p, fmt.Errorf("이름표 뒤의 덧붙임은 %s%s:<적힌 꼴> 하나뿐이다: %q", typoSign, typoName, label)
	}
	p.wrote = strings.TrimPrefix(p.wrote, typoName+":")
	return p, nil
}
