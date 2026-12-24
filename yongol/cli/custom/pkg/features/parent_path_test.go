//ff:func feature=features type=test control=iteration dimension=1
//ff:what parentPath — 키 경로의 마지막 마디를 뗀다
package features

import "testing"

func TestParentPath(t *testing.T) {
	cases := map[string]string{
		"a":                 "",
		"a.b":               "a",
		"a.b.c":             "a.b",
		"a[0]":              "a",
		"a.b[1]":            "a.b",
		"a.b[1].c":          "a.b[1]",
		"backend.auth.mode": "backend.auth",
	}
	for in, want := range cases {
		if got := parentPath(in); got != want {
			t.Errorf("parentPath(%q) = %q, want %q", in, got, want)
		}
	}
}
