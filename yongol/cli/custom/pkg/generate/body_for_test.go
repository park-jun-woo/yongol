//ff:func feature=generate type=test control=iteration dimension=1
//ff:what bodyFor — 자리의 크기: 1 MiB 한도, 기본 한도, 작업별 한도가 더 클 때, 넘침 없음
package generate

import (
	"math"
	"testing"
)

func TestBodyFor(t *testing.T) {
	for _, tc := range []struct {
		p           httpPolicy
		raw, values int64
	}{
		{httpPolicy{Body: 1 << 20, Multipart: 1 << 20}, 9 << 20, 36 << 20},
		{httpPolicy{Body: 8 << 20, Multipart: 32 << 20}, 40 << 20, 64 << 20},
		{httpPolicy{Body: 1 << 20, Multipart: 1 << 20, Overrides: map[string][2]int64{"Up": {2 << 20, 64 << 20}}}, 72 << 20, 36 << 20},
		{httpPolicy{Body: math.MaxInt64, Multipart: 1}, 8<<20 + 1<<50, 32<<20 + 4<<50},
	} {
		if d := bodyFor(tc.p, "main"); d.Package != "main" || d.Raw != tc.raw || d.Values != tc.values {
			t.Errorf("%+v: %+v", tc.p, d)
		}
	}
}
