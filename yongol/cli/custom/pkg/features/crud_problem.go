//ff:func feature=features type=util control=iteration dimension=1
//ff:what crudProblem — CRUD 값이 잘못된 까닭(맞으면 ""): 빈 값, C·R·U·D 말고 다른 글자, 순서·중복
package features

import "strings"

const crudOrder = "CRUD"

// crudProblem says why c is not a valid CRUD value, or "" when it is: one
// or more of the letters C, R, U, D, each at most once, in that order.
func crudProblem(c CRUD) string {
	if c == "" {
		return "must not be empty; omit the table when the op does not touch it"
	}
	last := -1
	for _, r := range string(c) {
		i := strings.IndexRune(crudOrder, r)
		if i < 0 {
			return "has " + string(r) + "; only the letters C, R, U, D are allowed"
		}
		if i <= last {
			return "must list each letter once in C, R, U, D order"
		}
		last = i
	}
	return ""
}
