//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamExist — end to end with the word table of testdata, whose 작 is an adjective: 느냐 and 느니 stand after an adjective's stem as a form written against the dictionary's attachment (작느냐, 작느니), as they do after the slot 었 or 겠 (작았느냐, 작겠느냐) and after a verb's stem (먹느냐); a closing only verbs take still does not stand after the stem or the slot (작는다 has no 작+는다, 작았는다 no 작+았+는다)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamExist(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"작았느냐": "\n작[ko:열쇠:형용사]+았[ko:선어말:았]+느냐[ko:맺음:느냐]\n",
		"작겠느냐": "\n작[ko:열쇠:형용사]+겠[ko:선어말:겠]+느냐[ko:맺음:느냐]\n",
		"먹느냐":  "\n먹[ko:열쇠:동사]+느냐[ko:맺음:느냐]\n",
		"작느냐":  "\n작[ko:열쇠:형용사]+느냐[ko:맺음:느냐]\n",
		"작느니":  "\n작[ko:열쇠:형용사]+느니[ko:맺음:느니]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	for in, not := range map[string]string{
		"작는다":  "작[ko:열쇠:형용사]+는다[ko:맺음:는다]",
		"작았는다": "작[ko:열쇠:형용사]+았[ko:선어말:았]+는다[ko:맺음:는다]",
	} {
		if got := streamText(r, in); strings.Contains(got, not) {
			t.Errorf("%s: %q read\n%s", in, not, got)
		}
	}
}
