//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what jsonPathSteps — "$"로 시작하는 jsonpath의 이름·번호 단계(와일드카드·필터·조각·재귀 앞에서 멈춘다)
package huoa

import "strings"

// jsonPathSteps returns the name and index steps of the jsonpath p, up to
// the first step that is neither (a wildcard, filter, slice, union or
// recursive step), after which the walk cannot judge. False when p does
// not start at the root "$".
func jsonPathSteps(p string) ([]pathStep, bool) {
	rest, ok := strings.CutPrefix(p, "$")
	if !ok {
		return nil, false
	}
	var out []pathStep
	for rest != "" {
		s, next, ok := nextStep(rest)
		if !ok {
			break
		}
		out = append(out, s)
		rest = next
	}
	return out, true
}
