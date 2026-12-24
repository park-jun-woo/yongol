//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what identityKind — "a"는 ALWAYS, "d"와 그 밖은 BY DEFAULT
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestIdentityKind(t *testing.T) {
	cases := []struct {
		when string
		want string
	}{
		{"a", schema.IdentityAlways},
		{"d", schema.IdentityByDefault},
		{"", schema.IdentityByDefault},
	}
	for _, c := range cases {
		if got := identityKind(c.when); got != c.want {
			t.Errorf("identityKind(%q) = %q, want %q", c.when, got, c.want)
		}
	}
}
