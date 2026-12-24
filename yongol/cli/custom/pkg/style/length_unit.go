//ff:func feature=style type=util control=sequence
//ff:what lengthUnit — 길이 값을 수와 단위로 나눈다("0"은 단위 없는 0)
package style

import (
	"strconv"
	"strings"
)

// lengthUnit splits a length into its number and unit. "0" is 0 with no
// unit; a value that is not a length is not ok.
func lengthUnit(v string) (float64, string, bool) {
	if v == "0" {
		return 0, "", true
	}
	m := lengthRe.FindStringSubmatch(strings.ToLower(v))
	if m == nil {
		return 0, "", false
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	return n, m[3], true
}
