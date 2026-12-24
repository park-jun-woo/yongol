//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what overwrite — 바이트 구간 앞에 repl을 쓰고 나머지는 공백으로(줄바꿈은 둔다)
package postgres

// overwrite puts repl at the start of b and blanks the rest of b except
// newlines. b is never shorter than repl: "$1" replaces at least "@x", and
// "t.*" replaces "sqlc.embed(t)".
func overwrite(b []byte, repl string) {
	for k := range b {
		switch {
		case k < len(repl):
			b[k] = repl[k]
		case b[k] != '\n':
			b[k] = ' '
		}
	}
}
