//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestExternalPackage — 독립 Go 모듈의 공개 사안·시스템·업무를 용골 서비스에서 호출한다
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/generate"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangcore/go/pkg/gen"
)

func TestExternalPackage(t *testing.T) {
	t.Setenv("GOWORK", "off")
	provider := "## tangdown:주제\n- 이 문서는 `parse` 의 `Provider` 이다\n" +
		"## tangdown:참조\n- `output` 는 `tangstd/response` 에서 참조한다\n- `cmp` 는 `tangstd/expression` 에서 참조한다\n" +
		"## tangdown:규칙\n- `ok` 는 {value: true} 을 기준으로 하는 `cmp`.`IsTrue` 쓰는 규칙이다\n" +
		"## tangdown:사안\n- `준비` 의 경우에\n  1. `ok` 는 일반 규칙이다\n- `Stop` 의 경우에\n  1. `ok` 는 일반 규칙이다\n" +
		"## tangdown:시스템\n- `검사` 시스템은 최대 2틱 동안\n  1. `준비` 판정한다\n  2. `Stop` 이면 종료한다\n" +
		"## tangdown:업무\n- `회신` 를 한다면\n  1. {answer: 42} 로 `output`.`JSON` 한다\n"
	doc, ds := tangdown.Parse("", []byte(provider), tangdown.KindFlow, "ko")
	if len(ds) > 0 {
		t.Fatal(ds)
	}
	src, err := gen.Generate(doc.AST)
	if err != nil {
		t.Fatal(err)
	}
	consumer := "## tangdown:주제\n- 이 문서는 `example` 의 `Run` 이다\n" +
		"## tangdown:참조\n- `분석` 는 `example.org/provider/parse` 에서 참조한다\n" +
		"## tangdown:업무\n- `Run` 를 한다면\n  1. `분석`.`검사` 시스템을 실행한다\n  2. `분석`.`준비` 이면 `분석`.`회신` 한다\n"
	dir := writeTree(t, map[string]string{
		"provider/go.mod":                             "module example.org/provider\n\ngo 1.27.5\n",
		"provider/parse/provider.go":                  src,
		"client/go.mod":                               "module example.org/client\n\ngo 1.27.5\nrequire example.org/provider v0.0.0\nreplace example.org/provider => ../provider\n",
		"client/yongol/manifest.yaml":                 "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: demo, version: 1.0.0}\nroles: []\nbackend: {module: example.org/client/gen, controller: opencli, tangdown: ko}\nfrontend: {enabled: false}\n",
		"client/yongol/tools/features.yaml":           "features:\n  - id: example\n    name: Example\n    desc: Example commands\n    ops:\n      - {op: Run, path: demo run, desc: Run}\n",
		"client/yongol/tools/api/opencli.yaml":        "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Demo, binary: demo, version: 1.0.0}\ncommands:\n  demo run: {kind: action, summary: Run}\n",
		"client/yongol/tools/services/example/Run.md": consumer,
	})
	specs := filepath.Join(dir, "client", "yongol")
	fs := yongol.ParseAll(specs)
	if len(fs.ParseDiagnostics) > 0 {
		t.Fatal(fs.ParseDiagnostics)
	}
	if d := checkAll(fs, ""); len(d) > 0 {
		t.Fatal(d)
	}
	target := filepath.Join(specs, "tools", "services", "example", "Run.md")
	if err := os.WriteFile(target, []byte(strings.Replace(consumer, "회신", "Missing", 1)), 0644); err != nil {
		t.Fatal(err)
	}
	bad := yongol.ParseAll(specs)
	if d := tangdown.Check(bad.Apps["tools"].Services); len(d) == 0 || !strings.Contains(d[0].Message, "Missing") {
		t.Fatalf("missing external endpoint diagnostic: %v", d)
	}
	if err := os.WriteFile(target, []byte(consumer), 0644); err != nil {
		t.Fatal(err)
	}
	if testing.Short() {
		return
	}
	arts := filepath.Join(dir, "out")
	if err := generate.Generate(fs, arts); err != nil {
		t.Fatal(err)
	}
	run := exec.Command("go", "run", "-mod=mod", "./cmd/demo", "run")
	run.Dir = filepath.Join(arts, "backend")
	if b, err := run.CombinedOutput(); err != nil || !strings.Contains(string(b), "42") {
		t.Fatalf("%v: %s", err, b)
	}
}
