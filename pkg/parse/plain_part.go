//ff:func feature=parse type=helper control=sequence
//ff:what plainPart — is a part one that is sent up under the word table's name in place of its closed set's: a determiner of plainDeterminers named by the set (한[관형사:한])
package parse

import "slices"

func plainPart(p Part) bool {
	return p.Name.Kind == determinerLabel && slices.Contains(plainDeterminers, p.Name.Form)
}
