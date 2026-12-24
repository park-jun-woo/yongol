//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what clientFullstack — testdata/client(바깥 중개자의 WebSocket 클라이언트)와 연결을 쥔 사용자 코드를 임시 폴더에 두고 edits(파일, 찾을 글, 바꿀 글)로 고쳐 읽은 Fullstack과 산출물 폴더. 찾을 글이 비면 새 파일이다
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func clientFullstack(t *testing.T, edits ...string) (*yongol.Fullstack, string) {
	t.Helper()
	dir := t.TempDir()
	specs := filepath.Join(dir, "yongol")
	if err := os.CopyFS(specs, os.DirFS(filepath.Join("testdata", "client"))); err != nil {
		t.Fatal(err)
	}
	placeFile(t, "client_link.go.txt", filepath.Join(specs, "worker", "custom", "pkg", "link", "link.go"))
	placeFile(t, "client_go.mod.txt", filepath.Join(specs, "worker", "custom", "go.mod"))
	for i := 0; i+2 < len(edits); i += 3 {
		path := filepath.Join(specs, edits[i])
		src, err := os.ReadFile(path)
		if edits[i+1] == "" {
			src, err = nil, nil
		}
		if err != nil || !strings.Contains(string(src), edits[i+1]) {
			t.Fatalf("%s has no %q (%v)", edits[i], edits[i+1], err)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(src), edits[i+1], edits[i+2], 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fs := yongol.ParseAll(specs)
	if len(fs.ParseDiagnostics) > 0 {
		t.Fatal(fs.ParseDiagnostics)
	}
	return fs, filepath.Join(dir, "arts")
}
