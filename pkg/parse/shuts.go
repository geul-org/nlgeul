//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what shuts — is one of the candidates of a sign of a pair a closing one (닫기): the letters written right onto such a sign may be markers of the word the sign closes (’용, )루)
package parse

func shuts(candidates []pairing) bool {
	for _, c := range candidates {
		if c.name == shutName {
			return true
		}
	}
	return false
}
