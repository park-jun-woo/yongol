//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what brandPathProblem — 깨끗한 상대 경로는 빈 문자열, 그 밖의 경로는 까닭
package manifest

import (
	"strings"
	"testing"
)

func TestBrandPathProblem(t *testing.T) {
	cases := map[string]string{
		"assets/logo.svg":   "",
		"logo.svg":          "",
		"https://x/l.svg":   "URL",
		"//x/l.svg":         "URL",
		"data:image/png,AA": "URL",
		"a\\b.png":          "backslash",
		"/abs/l.png":        "absolute",
		"C:/l.png":          "absolute",
		"..":                "leaves",
		"../l.png":          "leaves",
		"a/../../l.png":     "leaves",
		"./l.png":           "write \"l.png\"",
		"a//l.png":          "write \"a/l.png\"",
		"a/../l.png":        "write \"l.png\"",
	}
	for p, want := range cases {
		got := brandPathProblem(p)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("brandPathProblem(%q) = %q, want containing %q", p, got, want)
		}
	}
}
