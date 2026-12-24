//ff:func feature=features type=test control=sequence
//ff:what ParseLockFile — 없는 파일은 (nil, nil), 읽을 수 없으면 FTP-001, 있으면 ParseLock
package features

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseLockFile(t *testing.T) {
	dir := t.TempDir()
	l, diags := ParseLockFile(filepath.Join(dir, LockName))
	if l != nil || diags != nil {
		t.Errorf("missing file: %+v %v", l, diags)
	}
	l, diags = ParseLockFile(dir) // a directory cannot be read as a file
	expectDiags(t, diags, "FTP-001 0:0")
	if l != nil || diags[0].File != dir {
		t.Errorf("read error: %+v %v", l, diags)
	}
	path := filepath.Join(dir, LockName)
	if err := os.WriteFile(path, MarshalLock(Lock{Features: map[string]string{"post": "sha256:bb"}}), 0o644); err != nil {
		t.Fatal(err)
	}
	l, diags = ParseLockFile(path)
	expectDiags(t, diags)
	if l.Features["post"] != "sha256:bb" {
		t.Errorf("file: %+v", l)
	}
}
