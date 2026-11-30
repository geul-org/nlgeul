//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what readingPieces — the pieces of a reading of the misses table, in order: each "(hidden)letters[label]" (pieceOf), joined by + right after the closing bracket; anything else is an error
package parse

import (
	"fmt"
	"strings"
)

// A piece ends at its first closing bracket; a + after it begins the
// next piece. The letters of a piece hold no bracket and no +.
func readingPieces(reading string) ([]readPiece, error) {
	var out []readPiece
	for rest := reading; ; {
		end := strings.Index(rest, "]")
		if end < 0 {
			return nil, fmt.Errorf("조각은 글자[이름표] 꼴로 적는다: %q", rest)
		}
		p, err := pieceOf(rest[:end+1])
		if err != nil {
			return nil, err
		}
		out = append(out, p)
		rest = rest[end+1:]
		if rest == "" {
			return out, nil
		}
		if !strings.HasPrefix(rest, "+") || rest == "+" {
			return nil, fmt.Errorf("조각은 + 하나로 잇는다: %q", rest)
		}
		rest = rest[1:]
	}
}
