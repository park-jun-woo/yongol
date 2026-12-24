//ff:func feature=postgres type=parser control=sequence
//ff:what callRef — sqlc.<함수>(인자) 호출 하나를 읽는다(함수·인자 수·인자 꼴이 틀리면 err)
package postgres

import (
	"fmt"
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// callRef reads `sqlc.<fn>(<arg>)` at token i (the "sqlc" word). It is
// not a reference unless "." <word> "(" follow and the parenthesis
// closes. The function must be arg, narg, slice or embed, with exactly
// one argument that is a name, a 'string' or a "quoted identifier".
func callRef(f *sourceFile, i int) (sqlcRef, int, bool) {
	toks := f.tokens
	if i+3 >= len(toks) || toks[i+1].Token != pg.Token_ASCII_46 || !isWord(toks[i+2]) || toks[i+3].Token != pg.Token_ASCII_40 {
		return sqlcRef{}, i + 1, false
	}
	closing := f.matchParen(i + 3)
	if closing < 0 {
		return sqlcRef{}, i + 1, false
	}
	fn := strings.ToLower(f.text[toks[i+2].Start:toks[i+2].End])
	ref := callFnRef(fn)
	ref.start, ref.end = int(toks[i].Start), int(toks[closing].End)
	if ref.err != "" {
		return ref, closing + 1, true
	}
	first, last, n := f.callArg(i+4, closing)
	if n != 1 {
		ref.err = fmt.Sprintf("expected 1 parameter to sqlc.%s; got %d", fn, n)
		return ref, closing + 1, true
	}
	ok := false
	ref.name, ref.ident, ref.quoted, ok = f.callArgName(first, last)
	if !ok {
		ref.err = fmt.Sprintf("expected parameter to sqlc.%s to be a name, a 'string' or a \"quoted identifier\"; got %q", fn, f.spanText(first, last))
	}
	return ref, closing + 1, true
}
