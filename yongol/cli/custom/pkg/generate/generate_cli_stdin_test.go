//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 실제 Cobra 실행 파일에서 x-yongol-stdin의 JSON 입력·한도·거절과 원문 비노출, 옵션의 빈값과 생략 구분을 확인한다
package generate

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGenerateCLIStdin(t *testing.T) {
	flow := func(op, body string) string {
		return "# 예시\n\n## tangdown:주제\n- 이 문서는 `example` 의 `" + op + "` 이다\n\n## tangdown:참조\n- `response` 는 `tangstd/response` 에서 참조한다\n\n## tangdown:업무\n- `" + op + "` 를 한다면\n  1. " + body + " 로 `response`.`JSON` 한다\n"
	}
	specs := writeTree(t, map[string]string{
		"tools/features.yaml": `features:
  - id: example
    name: Example
    desc: Example commands
    ops:
      - {op: Check, path: demo check, desc: Check}
      - {op: Sub, path: demo check sub, desc: Sub}
      - {op: Compose, path: demo compose, desc: Compose}
`,
		"tools/api/opencli.yaml": `opencliVersion: 1.0.0-alpha.16
info: {title: Demo, binary: demo, version: 1.0.0}
commands:
  demo check:
    kind: action
    summary: Check one document
    x-yongol-stdin: input
    args:
      - {name: input, type: string, required: true}
    flags:
      - {name: count, type: integer}
  demo check sub:
    kind: action
    x-tangdown: Sub
    args:
      - {name: path, type: string, required: true}
  demo compose:
    kind: action
    flags:
      - {name: recipient, type: string}
      - {name: title, type: string, default: ""}
`,
		"tools/services/example/Check.md":   flow("Check", `{input: 맥락["request"]["input"], count: 맥락["query"]["count"]}`),
		"tools/services/example/Sub.md":     flow("Sub", `{path: 맥락["request"]["path"]}`),
		"tools/services/example/Compose.md": flow("Compose", `{recipient: 맥락["request"]["recipient"], title: 맥락["request"]["title"]}`),
		"aid/features.yaml": `features:
  - id: example
    name: Example
    desc: Example commands
    ops:
      - {op: Help, path: guide help, desc: Help}
      - {op: Scan, path: guide scan, desc: Scan}
`,
		"aid/api/opencli.yaml": `opencliVersion: 1.0.0-alpha.16
info: {title: Guide, binary: guide, version: 1.0.0}
commands:
  guide help: {kind: action}
  guide scan:
    kind: action
    x-yongol-stdin: input
    args:
      - {name: input, type: string, required: true}
`,
		"aid/services/example/Help.md": flow("Help", `{problem: 맥락["request"]["usage-error"]}`),
		"aid/services/example/Scan.md": flow("Scan", `{input: 맥락["request"]["input"]}`),
	})
	apps := map[string]*yongol.App{}
	for _, app := range []string{"tools", "aid"} {
		set, diags := tangdown.ParseDir(filepath.Join(specs, app), "ko")
		if len(diags) != 0 {
			t.Fatal(diags)
		}
		doc, diags := opencli.ParseFile(filepath.Join(specs, app, "api", "opencli.yaml"))
		if len(diags) != 0 {
			t.Fatal(diags)
		}
		ft, diags := features.ParseFile(filepath.Join(specs, app, "features.yaml"))
		if len(diags) != 0 {
			t.Fatal(diags)
		}
		if ds := opencli.CheckServices(doc, set, nil); len(ds) != 0 {
			t.Fatal(ds)
		}
		apps[app] = &yongol.App{Services: set, OpenCLI: doc, Features: ft}
	}
	off := false
	m := &manifest.Manifest{Backend: manifest.Backend{Module: "example.com/demo", Controller: "opencli"}, Frontend: &manifest.Frontend{Enabled: &off}}
	arts := t.TempDir()
	if err := Generate(&yongol.Fullstack{SpecsDir: specs, Manifest: &manifest.Document{Manifest: m}, Apps: apps}, arts); err != nil {
		t.Fatal(err)
	}
	if testing.Short() {
		return
	}
	bin := t.TempDir()
	build := exec.Command("go", "build", "-mod=mod", "-o", bin, "./cmd/demo", "./cmd/guide")
	build.Dir = filepath.Join(arts, "backend")
	build.Env = append(os.Environ(), "GOWORK=off")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, b)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	run := func(stdin string, args ...string) (int, string, string) {
		cmd := exec.CommandContext(ctx, filepath.Join(bin, args[0]), args[1:]...)
		var stdout, stderr bytes.Buffer
		cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(stdin), &stdout, &stderr
		_ = cmd.Run()
		return cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()
	}

	const limit = 1 << 20
	full := `{"a":"` + strings.Repeat("x", limit-8) + `"}`
	if len(full) != limit {
		t.Fatal(len(full))
	}
	for _, input := range []string{
		`{"n":1.23400,"big":9007199254740993,"far":1e999}`, " {}\n", "[]", "null", `"한글"`,
		`{"k":{"k":1},"l":[{"k":1},{"k":[2,"k","k"]}],"m":"k"}`, full,
	} {
		for _, args := range [][]string{{"demo", "check"}, {"guide", "scan"}} {
			code, out, errs := run(input, args...)
			var got struct{ Input string }
			if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || errs != "" || got.Input != input {
				t.Errorf("%v %.60q: exit=%d stdout=%.100q stderr=%.100q", args, input, code, out, errs)
			}
		}
	}
	for _, c := range []struct{ input, want string }{
		{"", "empty"}, {" \n\t", "empty"},
		{`{"secret":1}{"secret":2}`, "not exactly one valid JSON"},
		{`{"secret":1} secret`, "not exactly one valid JSON"},
		{`{secret`, "not exactly one valid JSON"},
		{"\ufeff" + `{"secret":1}`, "not exactly one valid JSON"},
		{"{\"secret\":\"\xff\"}", "UTF-8"},
		{`{"secret":1,"secret":2}`, "duplicate"},
		{`{"secret":1,"\u0073ecret":2}`, "duplicate"},
		{`[{"a":{"secret":[],"b":{},"secret":1}}]`, "duplicate"},
		{full + "\n", "exceeds 1 MiB"},
	} {
		for _, args := range [][]string{{"demo", "check"}, {"guide", "scan"}} {
			code, out, errs := run(c.input, args...)
			if code != 2 || !strings.Contains(errs, c.want) || strings.Contains(out+errs, "secret") || strings.Contains(out+errs, "xxx") {
				t.Errorf("%v %.60q: exit=%d stdout=%.200q stderr=%.200q", args, c.input, code, out, errs)
			}
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{`{"secret":1}`}, "positional arguments are not accepted"},
		{[]string{"--", `{"secret":1}`}, "positional arguments are not accepted"},
		{[]string{`--{"secret":1}`}, "invalid flag"},
		{[]string{`-{"secret":1}`}, "invalid flag"},
	} {
		for _, args := range [][]string{{"demo", "check"}, {"guide", "scan"}} {
			code, out, errs := run(`{}`, append(args, c.args...)...)
			if code != 2 || !strings.Contains(errs, c.want) || strings.Contains(out+errs, "secret") {
				t.Errorf("%v %q: exit=%d stdout=%q stderr=%q", args, c.args, code, out, errs)
			}
		}
	}
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"check", "--count", "3"}, 0, `{"count":3,"input":"{}"}`},
		{[]string{"check", "--count", "secret"}, 2, "invalid flag value"},
		{[]string{"check", "--help"}, 0, "at most 1 MiB (1048576 bytes)"},
		{[]string{"check", "--help"}, 0, "Check one document"},
		{[]string{"check", "--help"}, 0, "demo check [flags]"},
		// Commands that do not choose standard input keep their arguments.
		{[]string{"check", "sub", "a.json"}, 0, `{"path":"a.json"}`},
		{[]string{"check", "sub", "--nope"}, 2, "unknown flag: --nope"},
		{[]string{"check", "sub", "--help"}, 0, "demo check sub path [flags]"},
		// Without a default an omitted flag is absent; an empty one is "".
		{[]string{"compose"}, 0, `{"recipient":null,"title":""}`},
		{[]string{"compose", "--recipient="}, 0, `{"recipient":"","title":""}`},
		{[]string{"compose", "--recipient", "", "--title", ""}, 0, `{"recipient":"","title":""}`},
		{[]string{"compose", "--recipient", "a", "--title", "b"}, 0, `{"recipient":"a","title":"b"}`},
	} {
		code, out, errs := run(`{}`, append([]string{"demo"}, c.args...)...)
		if code != c.code || !strings.Contains(out+errs, c.want) || strings.Contains(out+errs, "secret") {
			t.Errorf("%q: exit=%d stdout=%q stderr=%q", c.args, code, out, errs)
		}
	}
	if _, out, _ := run("", "demo", "check", "sub", "--help"); strings.Contains(out, "Standard input") {
		t.Errorf("standard input help leaked into another command: %s", out)
	}

	// The writer never closes the pipe: too much input is refused at once, and
	// an interrupt ends a command that still waits for the rest.
	for _, c := range []struct {
		size, code int
		interrupt  bool
	}{{limit + 1, 2, false}, {limit / 2, 130, true}} {
		cmd := exec.CommandContext(ctx, filepath.Join(bin, "demo"), "check")
		pipe, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// More than a pipe holds, so a finished write means the command reads.
		if _, err := pipe.Write(bytes.Repeat([]byte(" "), c.size)); err != nil {
			t.Error(err)
		}
		if c.interrupt {
			if err := cmd.Process.Signal(os.Interrupt); err != nil {
				t.Error(err)
			}
		}
		_ = cmd.Wait()
		if got := cmd.ProcessState.ExitCode(); got != c.code {
			t.Errorf("open pipe of %d bytes: exit=%d, want %d", c.size, got, c.code)
		}
	}
}
