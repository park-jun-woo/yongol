//ff:func feature=style type=test control=iteration dimension=1
//ff:what sharedPath — Layout.Shared가 비면 <specs>/style.css, 있으면 specs 기준 경로(정리됨)인가
package style

import (
	"path/filepath"
	"testing"
)

func TestLayoutSharedPath(t *testing.T) {
	cases := []struct {
		shared, want string
	}{
		{"", filepath.Join("specs", "style.css")},
		{"frontend/style.css", filepath.Join("specs", "frontend", "style.css")},
		{"./web/../site.css", filepath.Join("specs", "site.css")},
	}
	for _, tc := range cases {
		if got := (Layout{Shared: tc.shared}).sharedPath("specs"); got != tc.want {
			t.Errorf("%q: %q, want %q", tc.shared, got, tc.want)
		}
	}
}
