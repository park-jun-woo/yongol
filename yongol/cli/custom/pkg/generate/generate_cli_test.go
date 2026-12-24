//ff:func feature=generate type=test control=iteration dimension=1
//ff:what OpenCLI에서 실제 Cobra 실행 파일을 빌드하고 TANGDOWN에 전달된 입력과 종료 상태를 확인한다.
package generate

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGenerateCLI(t *testing.T) {
	specs := writeTree(t, map[string]string{
		"tools/features.yaml": `features:
  - id: example
    name: Example
    desc: Example commands
    ops:
      - op: Catalog
        path: demo catalog
        desc: List diagnostics
        diagnostics:
          - code: ABC1
            severity: ERROR
            summary: Example diagnostic
            message: "failure {{.Evidence.Actual}}"
            explain: |
              ### Details
              ~~~sh
              # keep this comment
              ~~~
            languages: {Go: Include tests}
            verification: Check input
          - {code: ABC2, severity: guidance, summary: Naming advice}
      - op: Refuse
        path: demo refuse
        desc: Fail
      - op: Echo
        path: demo team show
        desc: Echo
`,
		"tools/api/opencli.yaml": `opencliVersion: 1.0.0-alpha.16
info: {title: Demo, binary: demo, version: 1.0.0}
global:
  flags:
    - {name: verbose, type: boolean}
commands:
  demo catalog: {kind: action, summary: List checks}
  demo refuse:
    kind: action
    exitCodes:
      - {status: UNAUTHORIZED_ERROR, code: 9, summary: Forbidden}
  demo team show:
    kind: action
    x-tangdown: Echo
    aliases: [ls]
    args:
      - {name: id, type: integer, required: true}
    flags:
      - name: name
        type: string
        default: fallback
        aliases: [n]
        alternativeSources:
          - {type: $ENV, property: DEMO_NAME}
      - {name: tag, type: string, variadic: true, choices: [{value: a}, {value: b}]}
    exitCodes:
      - {status: BAD_USER_INPUT_ERROR, code: 7, summary: Invalid input}
`,
		"tools/services/example/Refuse.md":  "# 거부\n\n## tangdown:주제\n- 이 문서는 `example` 의 `Refuse` 이다\n\n## tangdown:참조\n- `error` 는 `tangstd/errors` 에서 참조한다\n\n## tangdown:업무\n- `Refuse` 를 한다면\n  1. {code: 403, message: \"denied\"} 로 `error`.`Response` 한다\n",
		"tools/services/example/Echo.md":    "# 예시\n\n## tangdown:주제\n- 이 문서는 `example` 의 `Echo` 이다\n\n## tangdown:참조\n- `response` 는 `tangstd/response` 에서 참조한다\n\n## tangdown:업무\n- `Echo` 를 한다면\n  1. {id: 맥락[\"request\"][\"id\"], name: 맥락[\"query\"][\"name\"], verbose: 맥락[\"request\"][\"verbose\"], tag: 맥락[\"query\"][\"tag\"]} 로 `response`.`JSON` 한다\n",
		"tools/services/example/Catalog.md": "# 예시\n\n## tangdown:주제\n- 이 문서는 `example` 의 `Catalog` 이다\n\n## tangdown:참조\n- `response` 는 `tangstd/response` 에서 참조한다\n\n## tangdown:업무\n- `Catalog` 를 한다면\n  1. {catalog: 맥락[\"request\"][\"catalog\"]} 로 `response`.`JSON` 한다\n",
	})
	set, diags := tangdown.ParseDir(filepath.Join(specs, "tools"), "ko")
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	doc, diags := opencli.ParseFile(filepath.Join(specs, "tools", "api", "opencli.yaml"))
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	ft, diags := features.ParseFile(filepath.Join(specs, "tools", "features.yaml"))
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	off := false
	m := &manifest.Manifest{Backend: manifest.Backend{Module: "example.com/demo", Controller: "opencli"}, Frontend: &manifest.Frontend{Enabled: &off}}
	fs := &yongol.Fullstack{SpecsDir: specs, Manifest: &manifest.Document{Manifest: m}, Apps: map[string]*yongol.App{"tools": {Services: set, OpenCLI: doc, Features: ft}}}
	arts := t.TempDir()
	if err := Generate(fs, arts); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(arts, "backend")
	if _, err := os.Stat(filepath.Join(dir, "internal", "api")); !os.IsNotExist(err) {
		t.Fatal("unexpected HTTP controller")
	}
	manual, err := os.ReadFile(filepath.Join(arts, "demo-manual.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"## demo catalog", "### ABC1 (ERROR)", "#### Details", "# keep this comment", "**Go** — Include tests", "Check input", "failure {{.Evidence.Actual}}", "### ABC2 (guidance)", "Naming advice"} {
		if !strings.Contains(string(manual), want) {
			t.Errorf("manual missing %q: %s", want, manual)
		}
	}
	if testing.Short() {
		return
	}
	binary := filepath.Join(arts, "demo")
	build := exec.Command("go", "build", "-mod=mod", "-o", binary, "./cmd/demo")
	build.Dir = dir
	build.Env = append(os.Environ(), "GOWORK=off")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, b)
	}
	t.Setenv("DEMO_NAME", "env")
	for _, tc := range []struct {
		args string
		code int
		want string
	}{
		{"--version", 0, "1.0.0"},
		{"refuse", 9, "denied"},
		{"team show --help", 0, "--name"},
		{"catalog --help", 0, "List checks"},
		{"catalog --help", 0, "Example diagnostic"},
		{"catalog --help", 0, "Naming advice"},
		{"catalog", 0, "ABC1"},
		{"team ls 42 --verbose -n explicit --tag a --tag b", 0, `{"id":42,"name":"explicit","tag":["a","b"],"verbose":true}`},
		{"team show 12", 0, `{"id":12,"name":"env","tag":null,"verbose":false}`},
		{"team show", 7, "id is required"},
		{"team show string", 7, "id:"},
		{"team show 1 --tag wrong", 7, "tag:"},
		{"team missing", 2, "unknown command"},
	} {
		cmd := exec.Command(binary, strings.Fields(tc.args)...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		_ = cmd.Run()
		got, other := stdout.String(), stderr.String()
		if tc.code != 0 {
			got, other = other, got
		}
		if tc.args != "catalog --help" && strings.Contains(got, "ABC2") {
			t.Errorf("guidance leaked into %s: %s", tc.args, got)
		}
		if cmd.ProcessState.ExitCode() != tc.code || !strings.Contains(got, tc.want) || other != "" {
			t.Errorf("%s: exit=%d stdout=%q stderr=%q", tc.args, cmd.ProcessState.ExitCode(), stdout.String(), stderr.String())
		}
	}
}
