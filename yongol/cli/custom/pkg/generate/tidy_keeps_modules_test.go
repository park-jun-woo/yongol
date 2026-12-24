//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what tidyKeepsModules — 폴더에서 go mod tidy를 돌려, 직접 의존성이 늘거나 판이 바뀌면 시험을 실패로 둔다
package generate

import "testing"

func tidyKeepsModules(t *testing.T, dir string) {
	t.Helper()
	before := directModules(t, dir)
	goIn(t, dir, nil, "mod", "tidy")
	for path, version := range directModules(t, dir) {
		if before[path] != version {
			t.Errorf("go mod tidy chose %s %s, templates/go.mod.tmpl says %q", path, version, before[path])
		}
	}
}
