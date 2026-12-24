//ff:func feature=style type=test control=iteration dimension=1
//ff:what relPath 시험 — specs 안이면 상대 경로, 밖이거나 상대 경로를 구할 수 없으면 파일 이름만
package style

import "testing"

func TestRelPath(t *testing.T) {
	cases := []struct {
		dir, file string
		want      string
	}{
		{"/specs", "/specs/style.css", "style.css"},
		{"/specs", "/specs/frontend/admin/style.css", "frontend/admin/style.css"},
		{".", "style.css", "style.css"},
		{"/specs", "/other/style.css", "style.css"},
		{"/specs/frontend", "/specs", "specs"},
		{"/specs", "/specs/..x/style.css", "..x/style.css"},
		{"relative", "/abs/style.css", "style.css"},
	}
	for _, tc := range cases {
		if got := relPath(tc.dir, tc.file); got != tc.want {
			t.Errorf("relPath(%q, %q) = %q, want %q", tc.dir, tc.file, got, tc.want)
		}
	}
}
