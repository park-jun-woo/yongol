//ff:func feature=cli type=test control=sequence
//ff:what stmlSite — 페이지는 그 폴더, layouts 안 파일은 그 위 폴더
package cli

import (
	"path/filepath"
	"testing"
)

func TestSTMLSite(t *testing.T) {
	if dir, file := stmlSite("frontend/./index.html"); dir != "frontend" || file != filepath.Join("frontend", "index.html") {
		t.Errorf("page: %s %s", dir, file)
	}
	if dir, _ := stmlSite("frontend/layouts/main.html"); dir != "frontend" {
		t.Errorf("layout: %s", dir)
	}
}
