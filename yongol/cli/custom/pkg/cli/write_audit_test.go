//ff:func feature=cli type=test control=sequence
//ff:what writeAudit — 분리된 폴더에 0600 새 파일로 쓰고, 다시 쓰면 거부하며 원래 내용을 지킨다
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAudit(t *testing.T) {
	specs, root, out := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "audit")
	if err := writeAudit(specs, root, out, []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := writeAudit(specs, root, out, []byte("two")); err == nil {
		t.Error("overwrite: no error")
	}
	got, err := os.ReadFile(out)
	if err != nil || string(got) != "one" {
		t.Errorf("%q %v", got, err)
	}
	info, err := os.Lstat(out)
	if err != nil || info.Mode() != 0o600 {
		t.Errorf("%v %v", info, err)
	}
}
