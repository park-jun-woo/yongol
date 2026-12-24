//ff:func feature=postgres type=util control=selection
//ff:what sourceFile.callArgName — sqlc.* 인자 토큰을 이름으로('문자열', "따옴표 식별자", 점 이름)
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// callArgName reads the single argument of a sqlc.* call (tokens first..
// last): a 'string' or "quoted identifier" names the parameter by its
// content (quoted); otherwise it must be a bare, possibly dotted name
// written without spaces. ident is the text sqlc.embed puts before ".*":
// the content of a string, the identifier with its quotes otherwise.
func (f *sourceFile) callArgName(first, last int) (name, ident string, quoted, ok bool) {
	t := f.tokens[first]
	text := f.spanText(first, last)
	switch {
	case first == last && t.Token == pg.Token_SCONST && text[0] == '\'':
		name, ok = unquote(text, '\'')
		return name, name, true, ok
	case first == last && t.Token == pg.Token_IDENT && text[0] == '"':
		name, ok = unquote(text, '"')
		return name, text, true, ok
	case f.isDottedName(first, last):
		return text, text, false, true
	}
	return "", "", false, false
}
