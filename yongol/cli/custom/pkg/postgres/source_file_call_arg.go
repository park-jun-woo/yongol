//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what sourceFile.callArg — 호출 괄호 안 토큰에서 첫 인자의 첫·끝 토큰 번호와 인자 수
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// callArg looks at the tokens from index from up to (not including) the
// closing parenthesis: it returns the first and last non-comment token of
// the first argument and the number of arguments (commas at depth 0 plus
// one; 0 when there is no token).
func (f *sourceFile) callArg(from, closing int) (first, last, n int) {
	first, last = -1, -1
	depth := 0
	for i := from; i < closing; i++ {
		t := f.tokens[i]
		if isComment(t) {
			continue
		}
		if n == 0 {
			n, first = 1, i
		}
		if depth == 0 && t.Token == pg.Token_ASCII_44 {
			n++
		}
		depth += parenDelta(t)
		if n == 1 {
			last = i
		}
	}
	return first, last, n
}
