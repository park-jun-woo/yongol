//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what isQueryName — 쿼리 이름이 Go 식별자인지(sqlc validateQueryName과 같음)
package postgres

import "unicode"

// isQueryName reports whether name is a Go identifier: a letter or "_"
// then letters, digits or "_".
func isQueryName(name string) bool {
	for i, c := range name {
		letter := unicode.IsLetter(c) || c == '_'
		if !letter && (i == 0 || !unicode.IsDigit(c)) {
			return false
		}
	}
	return name != ""
}
