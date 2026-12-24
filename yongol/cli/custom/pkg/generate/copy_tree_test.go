//ff:func feature=generate type=test control=iteration dimension=1
//ff:what copyTree 시험 — 파일을 경로 그대로 복사하고 옛 파일은 남기며, 원본이 없으면 아무것도 안 하고, 쓸 수 없으면 오류
package generate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyTree(t *testing.T) {
	src := writeTree(t, map[string]string{"pay/pay.go": "package pay\n", "pay/README.md": "r", "pay/.env": "x", "pay/key.pem": "x", "pay/.git/config": "x", "pay/testdata/example.go": "x", "pay/unrelated.json": "x", "pay/assets.go": "package pay\nimport _ \"embed\"\n//go:embed safe.sql\nvar Text string\n", "pay/safe.sql": "select 1"})
	dst := writeTree(t, map[string]string{"old.go": "package old\n", "blocked": "x"})
	if err := copyTree(src, dst); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"pay/pay.go", "pay/README.md", "pay/safe.sql", "old.go"} {
		if _, err := os.Stat(filepath.Join(dst, p)); err != nil {
			t.Error(err)
		}
	}
	for _, file := range []string{".env", "key.pem", ".git/config", "testdata/example.go", "unrelated.json"} {
		if _, err := os.Stat(filepath.Join(dst, "pay", file)); !os.IsNotExist(err) {
			t.Errorf("unexpected copy %s", file)
		}
	}
	if err := copyTree(filepath.Join(src, "none"), dst); err != nil {
		t.Fatalf("missing src: %v", err)
	}
	if err := copyTree(src, filepath.Join(dst, "blocked")); err == nil {
		t.Fatal("dst under a file: want an error")
	}
}
