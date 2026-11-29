//ff:func feature=parse type=helper control=sequence
//ff:what soundedBase — the syllable 지, 찌 or 치 (with its first consonant kept) that r comes from when 어 fused into it is written as it sounds: r is ㅈ, ㅉ or ㅊ with ㅓ and no final consonant (저 → 지, 처 → 치); false for any other syllable
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

// 져, 쪄 and 쳐 sound [저], [쩌] and [처] (Standard pronunciation,
// clause 5, the first proviso), so they are written 저, 쩌 and 처 by
// ear.
func soundedBase(r rune) (rune, bool) {
	cho := rule.ChoOf(r)
	if rule.JongOf(r) != 0 || rule.JungOf(r) != jungEo || (cho != choJ && cho != choJJ && cho != choCH) {
		return 0, false
	}
	return r + rune((jungI-jungEo)*28), true
}
