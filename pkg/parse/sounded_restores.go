//ff:func feature=parse type=reader control=sequence
//ff:what soundedRestores — one more way of taking a fused 어 or 었 out of the syllable r when it is written as it sounds: 저, 쩌, 처 as 지, 찌, 치+어 (물리처 = 물리치+어) and 젔, 쩠, 첬 as the same +었 (물리첬다); none for any other syllable or piece
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func soundedRestores(r rune, lead int) []restore {
	piece := "어"
	if lead == rule.JongSS {
		r, piece = r-rune(rule.JongSS), "었"
	}
	base, ok := soundedBase(r)
	if !ok || (lead != rule.LeadVowel && lead != rule.JongSS) {
		return nil
	}
	return []restore{{base, piece}}
}
