//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestCustomResources — 로컬 모듈을 고정하고 embed SQL·Python 리소스만 복사한 백엔드가 오프라인에서 빌드되는지 확인한다
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCustomResources(t *testing.T) {
	root := writeTree(t, map[string]string{
		"api/custom/go.mod":                  "module demo\nrequire example.org/local v1.2.3\nreplace example.org/local => ../../lib\n",
		"lib/go.mod":                         "module example.org/local\ngo 1.27.5\n",
		"lib/lib.go":                         "package lib\nconst Answer=42\n",
		"api/custom/pkg/query/q.go":          "package query\nimport (\"embed\"; \"example.org/local\")\n//go:embed *.sql run.py\nvar Queries embed.FS\nconst Answer=lib.Answer\n",
		"api/custom/pkg/query/01.sql":        "select 1;",
		"api/custom/pkg/query/02.sql":        "select 2;",
		"api/custom/pkg/query/run.py":        "print(1)\n",
		"api/custom/pkg/query/other.py":      "print(2)\n",
		"api/custom/pkg/query/.hidden.sql":   "hidden",
		"api/custom/pkg/query/private.sql":   "private",
		"api/custom/pkg/query/.env":          "private",
		"api/custom/pkg/query/unrelated.txt": "unrelated",
		"backend/go.mod":                     "module demo\ngo 1.27.5\n",
	})
	src := filepath.Join(root, "api", "custom", "pkg", "query")
	if err := os.Symlink(filepath.Join(src, "private.sql"), filepath.Join(src, "outside.sql")); err != nil {
		t.Log(err)
	}
	project := &yongol.Fullstack{SpecsDir: root, Manifest: &manifest.Document{Manifest: &manifest.Manifest{}}, Apps: map[string]*yongol.App{"api": {}}}
	out := filepath.Join(root, "backend")
	if err := copyAppHosts(project, out); err != nil {
		t.Fatal(err)
	}
	if err := mergeCustomModules(project, out); err != nil {
		t.Fatal(err)
	}
	paths, err := os.ReadDir(filepath.Join(out, "pkg", "query"))
	if err != nil || len(paths) != 4 || paths[0].Name() != "01.sql" || paths[1].Name() != "02.sql" || paths[3].Name() != "run.py" {
		t.Fatalf("%v: %v", err, paths)
	}
	mod, err := os.ReadFile(filepath.Join(out, "go.mod"))
	if err != nil || !strings.Contains(string(mod), "example.org/local v1.2.3") {
		t.Fatalf("%v: %s", err, mod)
	}
	build := exec.Command("go", "build", "-mod=readonly", "./pkg/...")
	build.Dir = out
	build.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	for _, p := range []string{"../outside.sql", ".hidden.sql", "outside.sql", "private.sql"} {
		if err := os.WriteFile(filepath.Join(src, "q.go"), []byte("package query\nimport _ \"embed\"\n//go:embed "+p+"\nvar Q string\n"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := copyAppHosts(project, t.TempDir()); err == nil {
			t.Fatalf("accepted %s", p)
		}
	}
}
