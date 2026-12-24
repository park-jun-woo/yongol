//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what rewriteRefs — sqlc 표기를 같은 길이의 PostgreSQL 문법($1, t.*)으로 덮어 쓴다(줄바꿈 유지)
package postgres

// rewriteRefs returns text with every named parameter overwritten by
// "$1" and every sqlc.embed(t) by "t.*", padded with spaces so that byte
// offsets (and newlines) stay where they were. The number does not
// matter to the parser; positional parameters are already PostgreSQL.
func rewriteRefs(text string, refs []sqlcRef) string {
	b := []byte(text)
	for _, r := range refs {
		repl := "$1"
		if r.embed {
			repl = r.ident + ".*"
		}
		overwrite(b[r.start:r.end], repl)
	}
	return string(b)
}
