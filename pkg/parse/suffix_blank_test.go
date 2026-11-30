//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestSuffixBlank — a line whose four last columns are all - passes; the first of them written otherwise is the error, naming that column
package parse

import "testing"

func TestSuffixBlank(t *testing.T) {
	if err := suffixBlank(rowFor("짜리", "수와 단위 뒤", "-", "-", "-", "-")); err != nil {
		t.Fatal(err)
	}
	for col, row := range map[int][]string{
		3: {"짜리", "수와 단위 뒤", "받침 뒤", "-", "-", "읽음"},
		5: {"짜리", "수와 단위 뒤", "-", "-", "한 음절도", "-"},
		6: {"짜리", "수와 단위 뒤", "-", "-", "-", "읽음"},
	} {
		errHas(t, suffixBlank(rowFor(row...)), map[int]string{3: "3번째 칸", 5: "5번째 칸", 6: "6번째 칸"}[col], "-를 적는다")
	}
}
