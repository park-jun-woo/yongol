//ff:func feature=cli type=test control=iteration dimension=1
//ff:what appOf — app 폴더 안 파일은 그 app, 공용 SSOT·app이 아닌 폴더·specs 밖·파일 없음은 ""
package cli

import (
	"path/filepath"
	"testing"
)

func TestAppOf(t *testing.T) {
	specs := filepath.Join(t.TempDir(), "specs")
	apps := []string{"admin", "shop"}
	for _, c := range []struct{ file, want string }{
		{filepath.Join(specs, "shop", "api", "openapi.yaml"), "shop"},
		{filepath.Join(specs, "admin", "features.yaml"), "admin"},
		{filepath.Join(specs, "manifest.yaml"), ""},
		{filepath.Join(specs, "dbs", "main", "main.sql"), ""},
		{filepath.Join(specs, "other", "x.md"), ""},
		{filepath.Join(filepath.Dir(specs), "shop", "x.md"), ""},
		{"", ""},
	} {
		if got := appOf(specs, c.file, apps); got != c.want {
			t.Errorf("%q: %q, want %q", c.file, got, c.want)
		}
	}
}
