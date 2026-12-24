//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what fkAction — 참조 동작 코드 a r c n d와 빈 코드·모르는 코드를 동작 이름으로 바꾼다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestFkAction(t *testing.T) {
	cases := []struct{ code, want string }{
		{"a", schema.FKNoAction},
		{"", schema.FKNoAction},
		{"x", schema.FKNoAction},
		{"r", schema.FKRestrict},
		{"c", schema.FKCascade},
		{"n", schema.FKSetNull},
		{"d", schema.FKSetDefault},
	}
	for _, tc := range cases {
		t.Run("code "+tc.code, func(t *testing.T) {
			if got := fkAction(tc.code); got != tc.want {
				t.Errorf("fkAction(%q) = %q, want %q", tc.code, got, tc.want)
			}
		})
	}
}
