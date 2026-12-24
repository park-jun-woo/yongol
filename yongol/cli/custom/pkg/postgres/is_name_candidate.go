//ff:func feature=postgres type=util control=sequence
//ff:what isNameCandidate — 주석 줄을 sqlc가 name 주석으로 보는지("name"으로 시작하고 ":"가 있음)
package postgres

import "strings"

// isNameCandidate reports whether sqlc treats a comment line as query
// metadata: after "--" or "/*", the text starts with "name" (spaces
// aside) and holds a ":". sqlc then requires the exact form, so e.g.
// "-- names: ..." is an error, not a description.
func isNameCandidate(line string) bool {
	rest := line[2:]
	return strings.HasPrefix(strings.TrimSpace(rest), "name") && strings.Contains(rest, ":")
}
