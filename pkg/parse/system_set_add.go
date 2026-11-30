//ff:func feature=parse type=reader control=sequence
//ff:what add — one row of the table of systems put in: a form written in parentheses stands for every form of an open kind (the kind alone is the key), any other is a kind and form; either one written before is an error
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/data"
)

func (s systemSet) add(row data.Row) error {
	system, kind, form := row.Opt(0), row.Cells[1], row.Cells[2]
	if strings.HasPrefix(form, "(") && strings.HasSuffix(form, ")") {
		if _, ok := s.open[kind]; ok {
			return row.Errf(1, "열린 갈래가 앞 줄에 이미 적혀 있다")
		}
		s.open[kind] = system
		return nil
	}
	n := Name{Kind: kind, Form: form}
	if _, ok := s.pairs[n]; ok {
		return row.Errf(2, "같은 갈래와 무엇이 앞 줄에 이미 적혀 있다")
	}
	s.pairs[n] = system
	return nil
}
