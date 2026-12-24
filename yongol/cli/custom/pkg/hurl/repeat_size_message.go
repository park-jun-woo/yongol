//ff:func feature=hurl type=util control=selection
//ff:what repeatSizeMessage — 반복 수 오류 "{n,m}": n>m이면 범위 오류, u32를 넘으면 "decimal literal invalid", 1000 초과일 뿐이면 ""
package hurl

import (
	"strconv"
	"strings"
)

// repeatSizeMessage words a bad "{n}", "{n,}" or "{n,m}". Go rejects
// counts over 1000, the Rust crate does not; both reject a range whose
// start is past its end, and Rust rejects numbers that do not fit in 32
// bits.
func repeatSizeMessage(expr string) string {
	lo, hi, _ := strings.Cut(strings.Trim(expr, "{}"), ",")
	lo, hi = strings.TrimSpace(lo), strings.TrimSpace(hi)
	n, errN := strconv.ParseUint(lo, 10, 32)
	m, errM := strconv.ParseUint(hi, 10, 32)
	switch {
	case errN != nil || hi != "" && errM != nil:
		return "decimal literal invalid"
	case hi != "" && m < n:
		return "invalid repetition count range, the start must be <= the end"
	}
	return ""
}
