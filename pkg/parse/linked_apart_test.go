//ff:func feature=parse type=reader control=sequence
//ff:what TestLinkedApart — in a unit read as markers written apart the link vowel 으 at the unit's head begins a tail before a closing that takes it as a piece (으니), with no stem asked for; not before a closing that takes no 으 (으고); linked reads it so only in such a unit, and reads nothing where the pieces begin the unit
package parse

import "testing"

func TestLinkedApart(t *testing.T) {
	ni := []piece{{text: "니", names: "맺음:니", verdict: 1}}
	sc := scanOf("으니")
	sc.attach = true
	eu := piece{text: "으", names: euName}
	got := sc.linkedApart(eu, ni, "맺음:니")
	if len(got) != 1 || got[0].start != 0 || len(got[0].pieces) != 2 || got[0].pieces[0].names != euName || got[0].pieces[0].verdict <= 0 || got[0].head != headEuForm || got[0].gate != nil {
		t.Fatal(got)
	}
	if got = sc.linked(1, ni, "맺음:니", true); len(got) != 1 || got[0].start != 0 {
		t.Fatal("linked reads the unit's head so", got)
	}
	other := scanOf("으고")
	other.attach = true
	if got = other.linkedApart(eu, []piece{{text: "고"}}, "맺음:고"); got != nil {
		t.Fatal("before a closing that takes no 으", got)
	}
	if scanOf("으니").linked(1, ni, "맺음:니", true) != nil {
		t.Fatal("not in a unit with its stem")
	}
	if sc.linked(0, ni, "맺음:니", true) != nil {
		t.Fatal("nothing before the pieces")
	}
}
