//ff:func feature=cli type=test control=iteration dimension=1
//ff:what 재생성 시 기존 인가 목록만 정리하고 무관한 JSON과 심볼릭 링크는 보호한다
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGeneratedAuthz(t *testing.T) {
	const doc = `{"schema":"yongol-authz/v1","service":"shop","operations":[{"method":"GET","path":"/","operation_id":"Home"}]}`
	specs := t.TempDir()
	arts := writeTree(t, map[string]string{"authz.json": doc})
	if err := clearArts(specs, arts); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(arts, "authz.json")); !os.IsNotExist(err) {
		t.Fatal("stale authorization targets retained")
	}
	for _, bad := range []string{"{}", doc + "{}", `{"schema":"other"}`, `{"schema":"yongol-authz/v1","other":1}`} {
		dir := writeTree(t, map[string]string{"authz.json": bad})
		if clearArts(specs, dir) == nil || !isFile(dir, "authz.json") {
			t.Fatal("foreign JSON removed")
		}
	}
	dir := writeTree(t, map[string]string{"catalog": doc})
	if err := os.Symlink(filepath.Join(dir, "catalog"), filepath.Join(specs, "authz.json")); err != nil {
		t.Fatal(err)
	}
	if clearArts(dir, specs) == nil || !isFile(dir, "catalog") {
		t.Fatal("symlink accepted")
	}
}
