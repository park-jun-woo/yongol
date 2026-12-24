//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what joinInts — 정수 목록을 쉼표로 잇는다
package postgres

import (
	"strconv"
	"strings"
)

// joinInts joins integers with "," (no spaces).
func joinInts(xs []int) string {
	parts := make([]string, 0, len(xs))
	for _, x := range xs {
		parts = append(parts, strconv.Itoa(x))
	}
	return strings.Join(parts, ",")
}
