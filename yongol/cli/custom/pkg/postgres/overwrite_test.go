//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what overwrite — 구간 앞에 repl을 쓰고 나머지는 줄바꿈만 남기고 공백으로 채우는지
package postgres

import "testing"

func TestOverwrite(t *testing.T) {
	cases := []struct {
		b, repl, want string
	}{
		{"@abc\nd", "$1", "$1  \n "},
		{"@x", "$1", "$1"},
		{"sqlc.embed(\nt)", "t.*", "t.*        \n  "},
	}
	for _, tc := range cases {
		b := []byte(tc.b)
		overwrite(b, tc.repl)
		if string(b) != tc.want {
			t.Errorf("overwrite(%q, %q) = %q, want %q", tc.b, tc.repl, b, tc.want)
		}
	}
}
