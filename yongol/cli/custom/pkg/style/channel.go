//ff:func feature=style type=util control=selection
//ff:what channel — 색 함수 인자 하나를 수로(퍼센트면 full의 그 비율, deg 꼬리는 뗀다)
package style

import (
	"strconv"
	"strings"
)

// channel parses one color function argument: a number ("deg" suffix
// dropped) or a percentage of full.
func channel(s string, full float64) (float64, bool) {
	pct := strings.HasSuffix(s, "%")
	n, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSuffix(s, "%"), "deg"), 64)
	switch {
	case err != nil:
		return 0, false
	case pct:
		return n / 100 * full, true
	default:
		return n, true
	}
}
