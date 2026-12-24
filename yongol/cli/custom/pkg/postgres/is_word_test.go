//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what isWord — 식별자(따옴표 포함)·키워드는 낱말, 숫자·기호·문자열은 아닌지
package postgres

import "testing"

func TestIsWord(t *testing.T) {
	cases := []struct {
		sql  string
		want bool
	}{
		{"name", true},
		{`"Quoted"`, true},
		{"select", true},
		{"text", true},
		{"1", false},
		{"(", false},
		{"'s'", false},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		if got := isWord(f.tokens[0]); got != tc.want {
			t.Errorf("isWord(%q) = %v, want %v", tc.sql, got, tc.want)
		}
	}
}
