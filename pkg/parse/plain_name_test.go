//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestPlainName — the name a part is sent up under: a determiner named by its closed set takes the word table's name; an address, a path and a file's name are all 열:URI; a domain, a mail address, a run of letters and any other part keep the name they are read with (and are told to have none of their own to be sent up under)
package parse

import "testing"

func TestPlainName(t *testing.T) {
	for _, c := range []struct {
		in   Name
		want Name
		ok   bool
	}{
		{Name{determinerLabel, "한"}, Name{keyKind, determinerLabel}, true},
		{Name{"열", "주소"}, Name{"열", "URI"}, true},
		{Name{"열", "경로"}, Name{"열", "URI"}, true},
		{Name{"열", "파일명"}, Name{"열", "URI"}, true},
		{Name{"열", "도메인"}, Name{"열", "도메인"}, false},
		{Name{"열", "전자우편"}, Name{"열", "전자우편"}, false},
		{Name{"열", "IP"}, Name{"열", "IP"}, false},
		{Name{"열", "영숫자"}, Name{"열", "영숫자"}, false},
		{Name{"기호", "경로"}, Name{"기호", "경로"}, false},
		{Name{}, Name{}, false},
	} {
		if got, ok := plainName(Part{Text: "가", Name: c.in}); got != c.want || ok != c.ok {
			t.Errorf("%+v: %+v %v", c.in, got, ok)
		}
	}
}
