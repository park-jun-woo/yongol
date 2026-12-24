//ff:func feature=generate type=test control=sequence
//ff:what localDir 시험 — 모듈 캐시 폴더(path@version)는 "", 로컬 폴더는 그대로
package generate

import "testing"

func TestLocalDir(t *testing.T) {
	if got := localDir("/home/u/go/pkg/mod/github.com/x/y@v1.2.3"); got != "" {
		t.Errorf("cache: %q", got)
	}
	if got := localDir("/home/u/src/y"); got != "/home/u/src/y" {
		t.Errorf("local: %q", got)
	}
}
