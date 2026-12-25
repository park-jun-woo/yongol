//ff:func feature=cli type=test control=sequence
//ff:what fillAudit — 쓰기에 실패하면 오류를 돌려주고 파일에 자료를 남기지 않는다
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFillAudit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit")
	f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := fillAudit(f, []byte("data")); err == nil {
		t.Error("read-only file: no error")
	}
	if got, err := os.ReadFile(path); err != nil || len(got) != 0 {
		t.Errorf("%q %v", got, err)
	}
}
