//ff:func feature=features type=test control=iteration dimension=1
//ff:what crudProblem — C·R·U·D 순서 조합은 "", 빈 값·다른 글자·소문자·순서 어김·중복은 까닭
package features

import (
	"strings"
	"testing"
)

func TestCRUDProblem(t *testing.T) {
	cases := []struct {
		c    CRUD
		want string
	}{
		{"C", ""}, {"R", ""}, {"CRUD", ""}, {"RD", ""}, {"CU", ""},
		{"", "must not be empty"},
		{"X", "has X; only the letters"},
		{"c", "has c; only the letters"},
		{"CX", "has X"},
		{"RC", "C, R, U, D order"},
		{"CC", "C, R, U, D order"},
		{"CRUDC", "C, R, U, D order"},
	}
	for _, c := range cases {
		got := crudProblem(c.c)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("crudProblem(%q) = %q, want %q", c.c, got, c.want)
		}
	}
}
