//ff:func feature=style type=test control=iteration dimension=1
//ff:what isFile — 일반 파일만 참이고 폴더·없는 경로는 거짓인가
package style

import (
	"path/filepath"
	"testing"
)

func TestIsFile(t *testing.T) {
	dir := rbWriteSpecs(t, map[string]string{"a.css": "x", "sub/": ""})
	cases := []struct {
		rel  string
		want bool
	}{
		{"a.css", true},
		{"sub", false},
		{"missing.css", false},
		{"a.css/x", false},
	}
	for _, tc := range cases {
		if got := isFile(filepath.Join(dir, tc.rel)); got != tc.want {
			t.Errorf("isFile(%s) = %v, want %v", tc.rel, got, tc.want)
		}
	}
}
