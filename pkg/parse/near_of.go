//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what nearOf — a candidate of one word as the rules of a sentence read it, without the prefixes at its head (a word with a prefix is read as the word after the prefix: prefixLen): its stem as printed and the stem's name (both "" when its first part is no stem; the name is "" for a stem no table lists, named by a guess or not: stemKind), the name of its last part when that is not the stem, whether one of its parts is a closing (predKinds), the names of the parts that are not the stem (joined with "+"), and whether it is a run of signs alone with no name (signRun: ○○); a word that ends in a date holding its last full stop (dateStopped: 2005.3.1.) is read as a word that ends in the full stop, as it was when the full stop was a piece after the date: the name of its last part is the full stop's (a date is no nominal stem, so the word ends in no nominal either way)
package parse

import (
	"slices"
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func nearOf(br Branch) rule.Near {
	var n rule.Near
	if len(br.Words) == 0 || len(br.Words[0].Parts) == 0 {
		return n
	}
	parts := br.Words[0].Parts[prefixLen(br.Words[0].Parts):]
	if parts[0].Stem {
		n.Stem, n.Kind = parts[0].Text, stemKind(parts[0])
	}
	if last := parts[len(parts)-1]; !last.Stem {
		n.Last = last.Name.kindForm()
	}
	var marks []string
	for _, p := range parts {
		n.Pred = n.Pred || (!p.Stem && slices.Contains(predKinds, p.Name.Kind))
		if !p.Stem {
			marks = append(marks, p.Name.kindForm())
		}
	}
	n.Marks = strings.Join(marks, "+")
	n.Nominal = nominalEnd(parts)
	if dateStopped(parts) {
		n.Last = stopName
	}
	n.Modifiable = modifiable(parts)
	n.Signs = signRun(parts)
	return n
}
