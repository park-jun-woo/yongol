//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 기본 판 모듈 시험 — 만든 코드가 가져온 것만 적고, custom/go.mod의 판(높든 낮든)과 replace가 있으면 그것을 따른다
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestKeepDefaultModules(t *testing.T) {
	const limiter = "github.com/ulule/limiter/v3"
	for line, want := range map[string]string{
		"":                                       limiter + " v3.11.2",
		"require " + limiter + " v3.11.1":        limiter + " v3.11.1",
		"require " + limiter + " v3.99.0":        limiter + " v3.99.0",
		"replace " + limiter + " => ../../fork":  limiter + " => ./../fork",
		"exclude " + limiter + " v3.11.1":        limiter + " v3.11.2",
		"require example.org/dep v1.2.0":         limiter + " v3.11.2",
		"replace example.org/dep => ../../other": limiter + " v3.11.2",
	} {
		root := writeTree(t, map[string]string{
			"api/custom/go.mod":        "module local\n" + line + "\n",
			"backend/limit.go":         "package p\n\nimport _ \"" + limiter + "/drivers/store/memory\"\n",
			"backend/testdata/cors.go": "package p\n\nimport _ \"github.com/gin-contrib/cors\"\n",
			"backend/broken.go":        "package\n",
		})
		target := filepath.Join(root, "backend", "go.mod")
		if err := renderTemplate("go.mod.tmpl", target, goModData{Module: "local", HTTP: true}); err != nil {
			t.Fatal(err)
		}
		project := &yongol.Fullstack{SpecsDir: root, Manifest: &manifest.Document{Manifest: &manifest.Manifest{}}, Apps: map[string]*yongol.App{"api": {}}}
		if err := mergeCustomModules(project, filepath.Dir(target)); err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		src, err := os.ReadFile(target)
		got := string(src)
		if err != nil || !strings.Contains(got, want+"\n") || strings.Contains(got, "// default") || strings.Contains(got, "gin-contrib/cors") || strings.Contains(got, "coder/websocket") {
			t.Errorf("%s: want %q in\n%s (%v)", line, want, got, err)
		}
	}
}
