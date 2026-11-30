//ff:func feature=parse type=helper control=sequence
//ff:what isClosingKind — whether a kind of label is one the closings are named by (closingLabel: 맺음, 꾸밈, 이름)
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func isClosingKind(kind string) bool {
	return kind == closingLabel(0) || kind == closingLabel(rule.KindAdn) || kind == closingLabel(rule.KindNoun)
}
