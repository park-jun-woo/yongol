//ff:func feature=style type=util control=sequence
//ff:what funcArgs — 색 함수의 인자 셋과 불투명 여부(쉼표·빗금 꼴 모두, 알파가 1 미만이면 불투명 아님)
package style

import (
	"strings"
)

// funcArgs returns the three channel arguments of a color function such as
// "rgb(1 2 3 / 50%)" or "rgba(1, 2, 3, 0.5)", and whether the color is
// opaque (no alpha, or alpha 1 / 100%). ok is false when there are not
// three channels or the alpha is not a number.
func funcArgs(v string) (args []string, opaque, ok bool) {
	open := strings.IndexByte(v, '(')
	fields := strings.Fields(strings.NewReplacer(",", " ", "/", " ").Replace(strings.TrimSuffix(v[open+1:], ")")))
	if len(fields) < 3 || len(fields) > 4 {
		return nil, false, false
	}
	if len(fields) == 3 {
		return fields, true, true
	}
	alpha, okA := channel(fields[3], 1)
	return fields[:3], alpha >= 1, okA
}
