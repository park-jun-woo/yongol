//ff:func feature=orchestrator type=test control=sequence
//ff:what TestParseExtension — CLI 경로 치환과 소비자 사안 누락·중복을 검사한다
package yongol

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestParseExtension(t *testing.T) {
	files := map[string]string{
		"app/manifest.yaml":                   "extends: ../base\napiVersion: yongol/v1\nkind: Project\nmetadata: {name: demo, version: '0.8.0'}\nroles: []\nbackend: {module: example.org/demo, controller: opencli, tangdown: en}\nfrontend: {enabled: false}\n",
		"base/cli/features.yaml":              "features:\n  - id: quest\n    name: Quest\n    ops: [{op: Next, path: 'base next', public: true}]\n",
		"base/cli/api/opencli.yaml":           "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Base, version: '1.0.0', binary: base}\ncommands:\n  base next: {kind: action, summary: Next}\n",
		"base/cli/services/quest/Contract.md": "## tangdown:Subject\n- this document is `Contract` of `quest`\n\n## tangdown:Cases\n- define the case of `Ready`\n",
	}
	parse := func() *App {
		fs := ParseAll(filepath.Join(writeTree(t, files), "app"))
		if len(fs.ParseDiagnostics) > 0 {
			t.Fatal(fs.ParseDiagnostics)
		}
		return fs.Apps["cli"]
	}
	a := parse()
	if a.OpenCLI.Info.Binary != "demo" || a.OpenCLI.Commands[1].CommandLine != "demo next" || a.Features.Features[0].Ops[0].Path != "demo next" {
		t.Fatal(a)
	}
	if a.OpenCLI.Info.Version != "0.8.0" {
		t.Fatalf("project version: %q", a.OpenCLI.Info.Version)
	}
	ds := tangdown.Check(a.Services)
	if len(ds) == 0 || ds[0].Code != "TGV-009" || filepath.Base(ds[0].Pos.File) != "Contract.md" {
		t.Fatalf("missing: %v", ds)
	}
	const impl = "## tangdown:Subject\n- this document is `Worker` of `quest`\n\n## tangdown:See\n- see `expression` from `tangstd/expression`\n\n## tangdown:Rules\n- `useable` uses `expression`.`IsTrue` with {value: true}\n\n## tangdown:Cases\n- in case of `Ready`\n  1. `useable` is a general rule\n"
	files["app/cli/services/quest/Worker.md"] = impl
	if ds := tangdown.Check(parse().Services); len(ds) > 0 {
		t.Fatal(ds)
	}
	for _, extra := range []string{"app/cli/api/opencli.yaml", "app/cli/features.yaml", "app/other/services/quest/Extra.md", "base/manifest.yaml"} {
		files[extra] = ""
		fs := ParseAll(filepath.Join(writeTree(t, files), "app"))
		if len(fs.ParseDiagnostics) == 0 || !strings.HasPrefix(fs.ParseDiagnostics[0].Message, "extends:") {
			t.Errorf("%s not rejected: %v", extra, fs.ParseDiagnostics)
		}
		delete(files, extra)
	}
	files["go.mod"] = "module example.org/outside\n"
	files["pkg/probe/probe.go"] = "package probe\n"
	files["app/cli/services/quest/Worker.md"] = strings.Replace(impl, "tangstd/expression", "consumer/pkg/probe", 1)
	if fs := ParseAll(filepath.Join(writeTree(t, files), "app")); len(fs.ParseDiagnostics) == 0 || fs.ParseDiagnostics[0].Code != tangdown.CodeFuncs {
		t.Errorf("external consumer host: %v", fs.ParseDiagnostics)
	}
	files["app/cli/services/quest/Worker.md"] = impl
	files["app/cli/services/quest/Other.md"] = strings.NewReplacer("Worker", "Other", "useable", "another").Replace(impl)
	if ds := tangdown.Check(parse().Services); len(ds) == 0 {
		t.Fatal("duplicate accepted")
	}
}
