//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what suffixBlank — a line of the table of suffixes whose suffix is not read after a nominal has - in its four last columns (what they tell is asked of a suffix read after a nominal only): the first column written otherwise is an error
package parse

import "github.com/geul-org/nlgeul/pkg/data"

func suffixBlank(row data.Row) error {
	for col := 2; col < len(row.Cells); col++ {
		if row.Cells[col] != "-" {
			return row.Errf(col, "체언 뒤가 아닌 접미의 줄은 이 칸에 -를 적는다")
		}
	}
	return nil
}
