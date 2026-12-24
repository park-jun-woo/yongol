//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what isURL — 스킴://, //호스트, data:는 URL, 상대·절대 파일 경로는 아니다
package manifest

import "testing"

func TestIsURL(t *testing.T) {
	cases := map[string]bool{
		"https://x/a.css": true,
		"//x/a.css":       true,
		"data:text/css,a": true,
		"style.css":       false,
		"/srv/style.css":  false,
		"ui/data/app.css": false,
		"C:/ui/style.css": false,
	}
	for p, want := range cases {
		if got := isURL(p); got != want {
			t.Errorf("isURL(%q) = %v, want %v", p, got, want)
		}
	}
}
