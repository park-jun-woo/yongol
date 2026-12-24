//ff:func feature=generate type=test control=sequence
//ff:what generatePackage 시험 — app 폴더 아래 문서마다 파일과 공용 보조 파일, 참조 별칭 import를 백엔드 경로로; 파싱 안 된 문서, 패키지가 다른 문서, 폴더·파일 못 씀
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestGeneratePackage(t *testing.T) {
	specs, set := tangdownSpecs(t, nil)
	groups, err := groupDocs(set.Docs, filepath.Join(specs, "services"))
	if err != nil {
		t.Fatal(err)
	}
	backend := t.TempDir()
	src, err := generatePackage(groups["account"], "account", backend, "m", "shop", groups)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(backend, "internal", "tangdown", "shop", "services", "account")
	got, _ := os.ReadFile(filepath.Join(out, "GetMe.go"))
	if !strings.Contains(string(got), `"m/internal/model"`) || !strings.Contains(string(got), `"m/internal/tangdown/shop/services"`) || !strings.Contains(src, "package account") {
		t.Errorf("GetMe.go:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(out, tangdownHelpersFile)); err != nil {
		t.Error(err)
	}
	if _, err := generatePackage([]*tangdown.Document{{Path: "x.md"}}, ".", backend, "m", "shop", groups); err == nil {
		t.Error("not parsed: want an error")
	}
	other := *groups["."][0].AST
	other.Package = "other"
	mixed := []*tangdown.Document{groups["."][0], {Path: "y.md", AST: &other}}
	if _, err := generatePackage(mixed, ".", backend, "m", "shop", groups); err == nil {
		t.Error("two packages: want an error")
	}
	file := filepath.Join(t.TempDir(), "f")
	os.WriteFile(file, nil, 0o644)
	if _, err := generatePackage(groups["."], ".", file, "m", "shop", groups); err == nil {
		t.Error("backend under a file: want an error")
	}
	taken := t.TempDir()
	os.MkdirAll(filepath.Join(taken, "internal", "tangdown", "shop", "services", "users.go"), 0o755)
	if _, err := generatePackage(groups["."], ".", taken, "m", "shop", groups); err == nil {
		t.Error("document file taken by a directory: want an error")
	}
}
