//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what suffixesOnly — is a tail a run of suffixes alone (every piece is named 접미:…, nothing fused into the stem): 경 of 460년경
package parse

import "strings"

func suffixesOnly(t tail) bool {
	if t.base != 0 || len(t.pieces) == 0 {
		return false
	}
	for _, p := range t.pieces {
		if !strings.HasPrefix(p.names, "접미:") {
			return false
		}
	}
	return true
}
