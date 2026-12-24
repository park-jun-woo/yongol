//ff:func feature=postgres type=parser control=sequence
//ff:what atRef — "@"로 끝나는 연산자 토큰 바로 뒤에 붙은 식별자를 @x 매개변수로
package postgres

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// atRef reads `@name` at operator token i. The lexer makes "@" (or an
// operator ending in it, as in `=@id`) one token and the name the next;
// sqlc takes the last "@" when a letter or "_" follows it directly.
func atRef(f *sourceFile, i int) (sqlcRef, int, bool) {
	op := f.tokens[i]
	if !strings.HasSuffix(f.text[op.Start:op.End], "@") || i+1 >= len(f.tokens) {
		return sqlcRef{}, i + 1, false
	}
	next := f.tokens[i+1]
	if next.Start != op.End || !isWord(next) || !isIdentStart(f.text[next.Start]) {
		return sqlcRef{}, i + 1, false
	}
	name := f.text[next.Start:next.End]
	return sqlcRef{style: schema.ParamAt, start: int(op.End) - 1, end: int(next.End), name: name}, i + 2, true
}
