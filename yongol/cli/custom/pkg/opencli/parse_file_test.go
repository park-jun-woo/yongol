//ff:func feature=opencli type=test control=iteration dimension=1
//ff:what ParseFile — 공식 스키마와 논리 검증 및 Cobra 제약, 경로순·업무 연결 시험
package opencli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseFile(t *testing.T) {
	const good = `opencliVersion: 1.0.0-alpha.16
info: {title: Tool, binary: tool, version: "1.0.0"}
global:
  flags:
    - {name: verbose, type: boolean, default: false}
commands:
  tool user list:
    kind: action
    flags:
      - {name: count, type: integer, default: 10, aliases: [c]}
  tool inspect:
    kind: action
    x-tangdown: Check
    args:
      - {name: path, type: string}
`
	path := filepath.Join(t.TempDir(), "opencli.yaml")
	if _, ds := ParseFile(path); len(ds) != 1 || ds[0].Code != CodeRead {
		t.Fatal(ds)
	}
	if err := os.WriteFile(path, []byte(good), 0600); err != nil {
		t.Fatal(err)
	}
	doc, ds := ParseFile(path)
	if len(ds) != 0 || len(doc.Commands) != 4 || doc.Commands[1].OperationID != "Check" || doc.Commands[2].OperationID != "" || doc.Commands[3].OperationID != "UserList" {
		t.Fatalf("doc=%+v diagnostics=%v", doc, ds)
	}
	if ds := CheckApps([]*Document{doc, doc}); len(ds) != 1 || ds[0].Code != CodeBinary {
		t.Fatal(ds)
	}
	for _, c := range []struct{ old, mut, code string }{
		{"alpha.16", "alpha.15", CodeSpec},
		{"count, type: integer", "count, type: interger", CodeSpec},
		{"    flags:", "    flgas:", CodeSpec},
		{"kind: action", "kind: group", CodeSpec},
		{"tool inspect", "other inspect", CodeSpec},
		{"tool user list", "tool inspect <file>", CodeSpec},
		{"binary: tool", "binary: ../tool", CodeSpec},
		{"name: count", "name: count, alternativeSources: [{type: $ENV, property: TOOL_COUNT}]", ""},
		{"x-tangdown: Check", "x-tangdown: false", CodeSpec},
		{"[c]", "[cc]", CodeCommand},
		{"global:", "global:\n  exitCodes: [{status: BAD_USER_INPUT_ERROR, code: 0, summary: Invalid}]", CodeCommand},
		{"x-tangdown: Check", "x-tangdown: Check\n    exitCodes: [{status: BAD_USER_INPUT_ERROR, code: 0, summary: Invalid}]", CodeCommand},
		{"x-tangdown: Check", "x-tangdown: Check\n    exitCodes: [{status: BAD_USER_INPUT_ERROR, code: 1, summary: Invalid}]", ""},
		{"[c]", "[h]", CodeCommand},
		{"name: count", "name: verbose", CodeCommand},
		{"name: path", "name: verbose", CodeCommand},
		{"name: count", "name: version", CodeCommand},
		{"1.0.0-alpha.16", "1.0.0-alpha.16\nopencliVersion: 1.0.0-alpha.16", CodeSpec},
	} {
		if err := os.WriteFile(path, []byte(strings.Replace(good, c.old, c.mut, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		got, ds := ParseFile(path)
		if c.code == "" && got != nil && len(ds) == 0 {
			continue
		}
		if got != nil || len(ds) != 1 || ds[0].Code != c.code {
			t.Errorf("%s => %s: %v, %v", c.old, c.mut, got, ds)
		}
	}
}
