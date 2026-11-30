//ff:func feature=parse type=reader control=sequence
//ff:what closingMiss — a line whose piece is a closing: the closing tables have the name, the piece shows the right closing as it is printed (rightShown: (ㄹ)게), and the written form is Hangul syllables, whole or under a final consonant (ㄹ께, 께, 읍니다); the line is a closing's, with that form and lead and the right closing's name
package parse

import "fmt"

func closingMiss(m missLine, p readPiece, name string) (missLine, error) {
	right := closingByName(name)
	if right == nil {
		return missLine{}, fmt.Errorf("맺음 표에 %s가 없다", name)
	}
	shown := p.text
	if p.hidden != "" {
		shown = "(" + p.hidden + ")" + p.text
	}
	if shown != rightShown(right) {
		return missLine{}, fmt.Errorf("%s는 %s로 찍는다(조각 %q)", name, rightShown(right), shown)
	}
	lead, form, ok := leadOf(m.wrong)
	if !ok || lead < 0 || form == "" {
		return missLine{}, fmt.Errorf("틀린 맺음은 한글 음절이나 받침(ㄴ·ㄹ·ㅁ·ㅂ·ㅆ) 뒤의 한글 음절로 적는다: %q", m.wrong)
	}
	m.closing, m.form, m.lead, m.name = true, form, lead, name
	return m, nil
}
