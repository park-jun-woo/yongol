//ff:func feature=huoa type=util control=selection
//ff:what nextStep — jsonpath 나머지의 첫 단계와 그 뒤(이름·번호 단계가 아니면 거짓)
package huoa

import "strings"

// nextStep reads the first step of rest: ".name" or a bracket step. A
// recursive step (".."), a wildcard (".*") or anything else is not a plain
// step (false).
func nextStep(rest string) (pathStep, string, bool) {
	switch {
	case strings.HasPrefix(rest, ".."), strings.HasPrefix(rest, ".*"):
		return pathStep{}, "", false
	case strings.HasPrefix(rest, "."):
		return dotStep(rest[1:])
	case strings.HasPrefix(rest, "["):
		return bracketStep(rest[1:])
	default:
		return pathStep{}, "", false
	}
}
