//ff:func feature=cli type=test-helper control=sequence
//ff:what tangdownAppSpecs — TANGDOWN testdata(manifest.yaml과 services/를 한 폴더에 둔 것)를 specs 배치(manifest.yaml + <app>/services/)로 옮겨 놓은 임시 specs 폴더
package cli_test

import (
	"os"
	"path/filepath"
	"testing"
)

// tangdownAppSpecs copies a TANGDOWN testdata folder (manifest.yaml beside
// services/) into a temporary specs directory laid out by app: the
// manifest at its root and the services under the app folder app/.
func tangdownAppSpecs(t *testing.T, src, app string) string {
	t.Helper()
	specs := t.TempDir()
	m, err := os.ReadFile(filepath.Join(src, "manifest.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(specs, "manifest.yaml"), m, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(specs, app, "services"), os.DirFS(filepath.Join(src, "services"))); err != nil {
		t.Fatal(err)
	}
	return specs
}
