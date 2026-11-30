//ff:func feature=data type=reader control=sequence
//ff:what FileRows — the lines of a table in a file given when the program is run (not held in it, as the misses table), read and checked as rowsOf does with the path as the file's name; a file that cannot be read is the error of reading it
package data

import "os"

func FileRows(path string, cols int) ([]Row, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return rowsOf(path, string(text), cols)
}
