//ff:func feature=postgres type=util control=sequence
//ff:what isIdentStart — 바이트가 따옴표 없는 식별자의 첫 글자(ASCII 글자, _)인지
package postgres

// isIdentStart reports whether c may start an unquoted sqlc name: an ASCII
// letter or "_" (sqlc's own lexer rule).
func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
