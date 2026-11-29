//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestFractionSides — letters that are two numbers and one slash give the two numbers (digits with commas and one point; the first may begin with a sign at a number's front or the prefix 제); letters with no slash, two slashes, an empty side, a sign in the second number, another sign inside a number or a side that is no number give nothing
package parse

import "testing"

func TestFractionSides(t *testing.T) {
	for text, want := range map[string][2]string{
		"1/3": {"1", "3"}, "34/1,000": {"34", "1,000"}, "1.5/100": {"1.5", "100"}, "1,000/2,000": {"1,000", "2,000"},
		"-1/3": {"-1", "3"}, "$1/3": {"$1", "3"}, "제1/3": {"제1", "3"},
	} {
		left, right, ok := fractionSides(text)
		if !ok || left != want[0] || right != want[1] {
			t.Errorf("%q: %q %q %v", text, left, right, ok)
		}
	}
	for _, text := range []string{"13", "", "1/2/3", "/3", "1/", "-/3", "1/-3", "1/3~4", "1~2/3", "1/2-3/4", "a/3", "1/b", "1.2.3/4"} {
		if left, right, ok := fractionSides(text); ok || left != "" || right != "" {
			t.Errorf("%q is no fraction: %q %q", text, left, right)
		}
	}
}
