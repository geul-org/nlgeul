//ff:func feature=parse type=helper control=selection
//ff:what plainName — the name a part is sent up under when that is not the name it is read with, and whether it has one: a determiner named by its closed set is sent up under the word table's name (plainPart: 한[관형사:한] as 한[ko:열쇠:관형사]); what can be seen as a URI is sent up under one name, 열:URI, whichever of its three shapes it was read as (uriForms: an address that begins with a scheme, 열:주소; a path, 열:경로; a file's name, 열:파일명 — the rules inside tell the three apart as before)
package parse

import "slices"

// uriForms are the forms of the kind 열 that are read apart and sent up
// as one name: a scheme and what follows it is a URI (RFC 3986), a path
// and a file's name are relative references. uriName is that name.
var uriForms = []string{"주소", "경로", "파일명"}

var uriName = Name{Kind: "열", Form: "URI"}

func plainName(p Part) (Name, bool) {
	switch {
	case plainPart(p):
		return Name{keyKind, determinerLabel}, true
	case p.Name.Kind == uriName.Kind && slices.Contains(uriForms, p.Name.Form):
		return uriName, true
	}
	return p.Name, false
}
