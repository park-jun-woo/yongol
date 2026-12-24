//ff:func feature=huoa type=util control=sequence
//ff:what bracketStep — "[" 뒤의 단계: 따옴표 이름('name'·"name") 또는 음이 아닌 번호, 그 밖(*·?·:·,)은 거짓
package huoa

import (
	"strconv"
	"strings"
)

// bracketStep reads the step after a "[" up to its "]": a quoted name
// ('name' or "name") or a non-negative index. A wildcard, filter, slice,
// union or negative index is not a plain step (false).
func bracketStep(rest string) (pathStep, string, bool) {
	inner, next, ok := strings.Cut(rest, "]")
	if !ok || inner == "" {
		return pathStep{}, "", false
	}
	if q := inner[0]; len(inner) >= 2 && (q == '\'' || q == '"') && inner[len(inner)-1] == q {
		return pathStep{Name: inner[1 : len(inner)-1]}, next, true
	}
	if n, err := strconv.Atoi(inner); err != nil || n < 0 {
		return pathStep{}, "", false
	}
	return pathStep{Index: true}, next, true
}
