//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what mxParseSize — 생성기 ParseSize와 같은 규칙으로 크기 문자열을 바이트 수로 바꾼다(못 읽으면 그 까닭)
package manifest

import (
	"math"
	"strconv"
	"strings"
)

// mxParseSize mirrors the generator's middleware.ParseSize: a byte count or
// a count with B, KB, MB, GB, TB, KiB, MiB, GiB, TiB (case-insensitive).
// problem is empty when s reads, else it says why not (strconv's own error
// text for a count that is not a whole number) for the finding's message.
func mxParseSize(s string) (n int64, problem string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, "empty"
	}
	up := strings.ToUpper(s)
	var mult int64 = 1
	for _, suf := range []struct {
		tag string
		v   int64
	}{
		{"KIB", 1 << 10}, {"MIB", 1 << 20}, {"GIB", 1 << 30}, {"TIB", 1 << 40},
		{"KB", 1000}, {"MB", 1000 * 1000}, {"GB", 1000 * 1000 * 1000}, {"TB", 1000 * 1000 * 1000 * 1000},
		{"B", 1},
	} {
		if strings.HasSuffix(up, suf.tag) {
			up = strings.TrimSuffix(up, suf.tag)
			mult = suf.v
			break
		}
	}
	n, err := strconv.ParseInt(strings.TrimSpace(up), 10, 64)
	if err != nil {
		return 0, err.Error()
	}
	if n < 0 {
		return 0, "negative"
	}
	if n > math.MaxInt64/mult {
		return 0, "overflows int64"
	}
	return n * mult, ""
}
