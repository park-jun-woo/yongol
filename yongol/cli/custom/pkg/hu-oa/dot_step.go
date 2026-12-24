//ff:func feature=huoa type=util control=sequence
//ff:what dotStep — "." 뒤의 이름 단계("."·"[" 앞까지)와 그 뒤
package huoa

import "strings"

// dotStep reads the name after a "." up to the next "." or "[". An empty
// name is not a step (false).
func dotStep(rest string) (pathStep, string, bool) {
	i := strings.IndexAny(rest, ".[")
	if i < 0 {
		i = len(rest)
	}
	if i == 0 {
		return pathStep{}, "", false
	}
	return pathStep{Name: rest[:i]}, rest[i:], true
}
