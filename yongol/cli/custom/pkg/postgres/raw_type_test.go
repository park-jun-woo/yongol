//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what rawType — 이름 뒤에 수정자 괄호와 배열 차원마다 []를 붙인다
package postgres

import "testing"

func TestRawType(t *testing.T) {
	cases := []struct {
		name string
		mods []int
		dims int
		want string
	}{
		{"text", nil, 0, "text"},
		{"varchar", []int{255}, 0, "varchar(255)"},
		{"numeric", []int{10, 2}, 0, "numeric(10,2)"},
		{"int4", nil, 2, "int4[][]"},
		{"varchar", []int{20}, 1, "varchar(20)[]"},
	}
	for _, c := range cases {
		if got := rawType(c.name, c.mods, c.dims); got != c.want {
			t.Errorf("rawType(%q, %v, %d) = %q, want %q", c.name, c.mods, c.dims, got, c.want)
		}
	}
}
