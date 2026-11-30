//ff:func feature=parse type=reader control=sequence
//ff:what suffixRowOf — one suffix from a line of the table of suffixes: its form and its place (after a nominal, after a number and its unit, after a unit with no number too); for one read after a nominal also what must stand before it, whether particles follow it, whether a stem of one syllable takes it and whether it is read right after a number, and it is a particle named 접미:<form>, in the place of a suffix in chains (rule.LinkSuffix) or of a suffix that ends its word (rule.LinkLast); the four last columns of any other line are -
package parse

import "github.com/geul-org/nlgeul/pkg/data"

func suffixRowOf(row data.Row) (suffixRow, error) {
	lead, form, err := FormOf(row, 0)
	if err != nil {
		return suffixRow{}, err
	}
	if lead != 0 || form == "" {
		return suffixRow{}, row.Errf(0, "접미의 꼴은 한글 음절로만 적는다")
	}
	place, err := row.Pick(1, suffixPlaces)
	if err != nil {
		return suffixRow{}, err
	}
	out := suffixRow{entry: entry{name: "접미:" + form, form: form, class: classParticle}, marks: place}
	if place != suffixNoun {
		return out, suffixBlank(row)
	}
	if out.entry.after, err = row.Pick(2, AfterNames); err != nil {
		return suffixRow{}, err
	}
	if out.entry.slot, err = row.Pick(3, SuffixNames); err != nil {
		return suffixRow{}, err
	}
	long, err := row.Pick(4, suffixLengths)
	if err != nil {
		return suffixRow{}, err
	}
	number, err := row.Pick(5, suffixNumbers)
	out.marks |= long | number
	return out, err
}
