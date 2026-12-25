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

func TestEmbeddedSubscriptionBytes(t *testing.T) {
	const rule = "## tangdown:주제\r\n- 이 문서는 `policy` 의 `Subscription` 이다\r\n" +
		"## tangdown:참조\r\n- `비교` 는 `tangstd/expression` 에서 참조한다\r\n" +
		"## tangdown:규칙\r\n- `선택` 은 {value: 맥락[\"payload\"][\"ok\"]} 을 기준으로 하는 `비교`.`IsTrue` 쓰는 규칙이다\r\n" +
		"## tangdown:사안\r\n- `수신` 의 경우에\r\n  1. `선택` 은 일반 규칙이다\r\n"
	root := writeTree(t, map[string]string{
		"cli/custom/pkg/home/inbox.go":                  "package home\nimport _ \"embed\"\n//go:embed subscriptions/decision.md\nvar decisionRule string\n",
		"cli/custom/pkg/home/subscriptions/decision.md": rule,
		"cli/custom/pkg/home/subscriptions/note.md":     "not embedded",
	})
	project := &yongol.Fullstack{SpecsDir: root, Manifest: &manifest.Document{Manifest: &manifest.Manifest{}}, Apps: map[string]*yongol.App{"cli": {}}}
	out := t.TempDir()
	if err := copyAppHosts(project, out); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(out, "pkg", "home", "subscriptions")
	if b, err := os.ReadFile(filepath.Join(dir, "decision.md")); err != nil || string(b) != rule {
		t.Fatalf("subscription bytes changed: %q, %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "note.md")); !os.IsNotExist(err) {
		t.Fatalf("unexpected note: %v", err)
	}
}
