//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestSoundedBase — 저, 쩌 and 처 come from 지, 찌 and 치; a syllable with a final consonant, another vowel or another first consonant comes from none
package parse

import "testing"

func TestSoundedBase(t *testing.T) {
	for in, want := range map[rune]rune{'저': '지', '쩌': '찌', '처': '치'} {
		if got, ok := soundedBase(in); !ok || got != want {
			t.Errorf("%c: %c %v", in, got, ok)
		}
	}
	for _, in := range []rune{'전', '자', '져', '서', '더', 'a'} {
		if got, ok := soundedBase(in); ok || got != 0 {
			t.Errorf("%c: %c", in, got)
		}
	}
}
