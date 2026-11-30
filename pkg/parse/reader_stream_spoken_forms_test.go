//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamSpokenForms — end to end with a small word table: the conjunction written as it is spoken stands whole under the standard word's name beside the verb and its closing (그리구); 논 is 놓 with the modifying ㄴ, alone, written onto a main verb's 어/아 form as the auxiliary (그려논) and at the end of a longer stem (내논); 아냐 is 아니 and the closing 야, and not before 요; the quoting 다는데 is one closing (찾았다는데); an auxiliary particle stands right after the quoting 리라고 and 으리라고 (능하리라고는, 받으리라고도); 느냐 and 느니 stand after an adjective's stem (아니느냐, 좋느니)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamSpokenForms(t *testing.T) {
	r, err := New(Options{Words: "testdata/words-spoken-forms.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"그리구":    "\n그리구[ko:접속 부사:그리고]\n",
		"그리구 ":   "\n그리[ko:열쇠:동사]+구[ko:맺음:고]\n",
		"논":      "\n놓[ko:열쇠:동사]+(ㄴ)[ko:꾸밈:ㄴ]\n",
		"그려논":    "놓[ko:보조 용언:놓]+(ㄴ)[ko:꾸밈:ㄴ]\n",
		"내논":     "\n내놓[ko:열쇠:동사]+(ㄴ)[ko:꾸밈:ㄴ]\n",
		"아냐":     "\n아니[ko:열쇠:형용사]+야[ko:맺음:야]\n",
		"찾았다는데":  "\n찾[ko:열쇠:동사]+았[ko:선어말:았]+다는데[ko:맺음:다는데]\n",
		"능하리라고는": "\n능하[ko:열쇠:형용사]+리라고[ko:맺음:리라고]+는[ko:보조사:는]\n",
		"받으리라고도": "\n받[ko:열쇠:동사]+으리라고[ko:맺음:으리라고]+도[ko:보조사:도]\n",
		"아니느냐":   "\n아니[ko:열쇠:형용사]+느냐[ko:맺음:느냐]\n",
		"좋느니":    "\n좋[ko:열쇠:형용사]+느니[ko:맺음:느니]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	for in, not := range map[string]string{
		"아냐요": "아니[ko:열쇠:형용사]+야[ko:맺음:야]",
		"노니":  "놓[ko:열쇠:동사]",
	} {
		if got := streamText(r, in); strings.Contains(got, not) {
			t.Errorf("%s: %q read\n%s", in, not, got)
		}
	}
	lone := streamText(r, "논")
	if std, short := strings.Index(lone, "놀[ko:열쇠:동사]+(ㄴ)[ko:꾸밈:ㄴ]"), strings.Index(lone, "놓[ko:열쇠:동사]+(ㄴ)[ko:꾸밈:ㄴ]"); std < 0 || short < std {
		t.Errorf("논: the reading of the standard comes first\n%s", lone)
	}
}
