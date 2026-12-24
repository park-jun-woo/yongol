//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what hostNameProblem — 소문자 라벨을 점으로 이은 이름만 통과(라벨 63자, 전체 253자)
package manifest

import (
	"strings"
	"testing"
)

func TestHostNameProblem(t *testing.T) {
	for h, ok := range map[string]bool{
		"example.com":                     true,
		"localhost":                       true,
		"a-b.c1.example":                  true,
		strings.Repeat("a", 63) + ".com":  true,
		strings.Repeat("a", 64) + ".com":  false,
		strings.Repeat("a.", 127) + "com": false,
		"":                                false,
		"Example.com":                     false,
		"example.com.":                    false,
		"https://example.com":             false,
		"example.com:80":                  false,
		"example.com/x":                   false,
		"*.example.com":                   false,
		"-a.com":                          false,
		"a-.com":                          false,
		" example.com":                    false,
	} {
		if got := hostNameProblem(h) == ""; got != ok {
			t.Errorf("hostNameProblem(%q) ok = %v, want %v", h, got, ok)
		}
	}
}
