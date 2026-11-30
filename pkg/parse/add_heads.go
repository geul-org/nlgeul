//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what addHeads — the particles among some entries, kept by the first letter of their forms; not 고 of anyName, which is read only after another particle and so begins no run of particles after a word, nor the 고 of quotation read only right after a quotation mark that may close (quoted)
package parse

func (ix *index) addHeads(list []*entry) {
	for _, e := range list {
		if f := []rune(e.form); e.class == classParticle && e.name != anyName && !e.quoted {
			ix.heads[f[0]] = append(ix.heads[f[0]], e.form)
		}
	}
}
