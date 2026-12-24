//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what specsPathProblem — 깨끗한 상대 경로는 빈 문자열, 그 밖은 까닭(URL 문구는 이미지가 아닌 파일 일반)
package manifest

import (
	"strings"
	"testing"
)

func TestSpecsPathProblem(t *testing.T) {
	cases := map[string]string{
		"style.css":       "",
		"ui/app.css":      "",
		"features":        "",
		"https://x/a.css": "put the file in the specs folder",
		"//x/a.css":       "URL",
		"data:text/css,a": "URL",
		"ui\\app.css":     "backslash",
		"/srv/style.css":  "absolute",
		"C:/style.css":    "absolute",
		"..":              "leaves",
		"../style.css":    "leaves",
		"./style.css":     "write \"style.css\"",
		"ui//app.css":     "write \"ui/app.css\"",
		"features/":       "write \"features\"",
	}
	for p, want := range cases {
		got := specsPathProblem(p)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("specsPathProblem(%q) = %q, want containing %q", p, got, want)
		}
	}
}
