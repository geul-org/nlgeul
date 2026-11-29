//ff:func feature=parse type=reader control=sequence
//ff:what namingBarred — is a copula tail that starts at the place given not read once more after a naming closing (afterNaming): at the unit's first letter nothing stands before it, and at its second the one syllable before it is read so only when the word table has no nominal of that syllable (맒인가: 말+(ㅁ)+이+(ㄴ)가, for 맒 is no row); a row of the table reads its own word (함이다, 됨이다, 봄이다: the registered word comes first and the rule is the net under it)
package parse

func (sc *scan) namingBarred(start int) bool {
	return start < 1 || (start == 1 && sc.ix.lex[string(sc.s[:1])].kinds&kindNominal != 0)
}
