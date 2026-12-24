//ff:func feature=generate type=test control=sequence
//ff:what renderTemplate 시험 — go.mod·Go 파일 쓰기, 없는 템플릿·실행 오류·gofmt 오류·폴더 못 만듦
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderTemplate(t *testing.T) {
	dir := writeTree(t, map[string]string{"file": "x"})
	mod := filepath.Join(dir, "be", "go.mod")
	if err := renderTemplate("go.mod.tmpl", mod, goModData{Module: "example.com/be", Tangdown: true, Replaces: []replaceData{{"github.com/tangine/tangcore/go", "/src/tangcore/go"}}}); err != nil {
		t.Fatal(err)
	}
	if src, _ := os.ReadFile(mod); !strings.Contains(string(src), "module example.com/be") || !strings.Contains(string(src), "github.com/tangine/tangcore/go v1.0.2") || !strings.Contains(string(src), "github.com/tangine/tangstd/go v1.0.2") || !strings.Contains(string(src), "\tgithub.com/tangine/tangcore/go => /src/tangcore/go\n)") {
		t.Errorf("go.mod:\n%s", src)
	}
	if err := renderTemplate("convert.go.tmpl", filepath.Join(dir, "be", "convert.go"), nil); err != nil {
		t.Fatal(err)
	}
	if err := renderTemplate("nope.tmpl", filepath.Join(dir, "x"), nil); err == nil {
		t.Error("missing template: want an error")
	}
	if err := renderTemplate("go.mod.tmpl", filepath.Join(dir, "x"), 3); err == nil {
		t.Error("data without Module: want an error")
	}
	if err := renderTemplate("go.mod.tmpl", filepath.Join(dir, "x.go"), goModData{Module: "m"}); err == nil {
		t.Error("go.mod is not Go source: want a gofmt error")
	}
	if err := renderTemplate("convert.go.tmpl", filepath.Join(dir, "file", "convert.go"), nil); err == nil {
		t.Error("directory under a file: want an error")
	}
}
