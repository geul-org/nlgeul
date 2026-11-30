//ff:func feature=rule type=rule control=iteration dimension=1
//ff:what TestKindOrNameListed — applies (+1, with the kind as evidence) when the part before the colon of the fact the list asks for is in the list (단위 of 단위:년 as the last piece of the word before) or the whole name is (접미:여, while 접미:들 of the same kind is not); -1 for another kind, an empty fact and no candidate; Not turns each around
package rule

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestKindOrNameListed(t *testing.T) {
	ctxOf := func(last string) toulmin.Context {
		ctx := toulmin.NewContext()
		ctx.Set(KeyAround, Around{Self: Near{Stem: "전", Kind: "열쇠:체언"}, Before: []Near{{Stem: "10", Last: last}}})
		return ctx
	}
	items := []string{"이름", "단위", "접미:여"}
	for _, c := range []struct {
		name string
		ctx  toulmin.Context
		not  bool
		want float64
		fact any
	}{
		{"a kind of the list", ctxOf("단위:년"), false, 1, "단위"},
		{"a whole name of the list", ctxOf("접미:여"), false, 1, "접미"},
		{"another name of that kind", ctxOf("접미:들"), false, -1, "접미"},
		{"another kind", ctxOf("맺음:다"), false, -1, "맺음"},
		{"empty fact", ctxOf(""), false, -1, ""},
		{"no candidate", toulmin.NewContext(), false, -1, ""},
		{"not, a whole name of the list", ctxOf("접미:여"), true, -1, "접미"},
		{"not, another name of that kind", ctxOf("접미:들"), true, 1, "접미"},
	} {
		specs := toulmin.Specs{&List{Name: "kinds", Of: ListPrevLast, Items: items}}
		if c.not {
			specs = append(specs, &Not{})
		}
		got, fact := KindOrNameListed(c.ctx, specs)
		if got != c.want || fact != c.fact {
			t.Errorf("%s: KindOrNameListed = %v, %v; want %v, %v", c.name, got, fact, c.want, c.fact)
		}
	}
}
