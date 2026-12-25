//ff:func feature=opencli type=test control=iteration dimension=1
//ff:what x-yongol-stdin — 유일한 필수 문자열 인자만 허용하고 나머지 선언은 기존 진단으로 거절한다
package opencli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBindStdin(t *testing.T) {
	const good = `opencliVersion: 1.0.0-alpha.16
info: {title: Tool, binary: tool, version: "1.0.0"}
commands:
  tool check:
    kind: action
    x-yongol-stdin: input
    args:
      - {name: input, type: string, required: true}
`
	path := filepath.Join(t.TempDir(), "opencli.yaml")
	for _, c := range []struct {
		old, mut  string
		ok, stdin bool
	}{
		{"", "", true, true},
		{"    x-yongol-stdin: input\n", "", true, false},
		{"x-yongol-stdin: input", "x-yongol-stdin: other", false, false},
		{"x-yongol-stdin: input", "x-yongol-stdin: true", false, false},
		{"x-yongol-stdin: input", "x-yongol-stdin: \"\"", false, false},
		{"x-yongol-stdin: input", "x-yongol-stdin:", false, false},
		{"type: string", "type: integer", false, false},
		{", required: true", "", false, false},
		{"required: true", "required: true, variadic: true", false, false},
		{"required: true", "required: true, passthrough: true", false, false},
		{"required: true}", "required: true}\n      - {name: more, type: string}", false, false},
		{"    args:\n      - {name: input, type: string, required: true}\n", "", false, false},
		{"commands:\n  tool check:\n    kind: action\n    x-yongol-stdin: input", "commands:\n  tool:\n    kind: group\n    x-yongol-stdin: input\n  tool check:\n    kind: action", false, false},
	} {
		if err := os.WriteFile(path, []byte(strings.Replace(good, c.old, c.mut, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		doc, ds := ParseFile(path)
		if !c.ok {
			if doc != nil || len(ds) != 1 || ds[0].Code != CodeSpec {
				t.Errorf("%q => %q: accepted or wrong diagnostic: %v", c.old, c.mut, ds)
			}
			continue
		}
		if len(ds) != 0 || slices.Contains(doc.Commands[1].ArgsModifiers, "<stdin>") != c.stdin {
			t.Errorf("%q => %q: doc=%+v diagnostics=%v", c.old, c.mut, doc, ds)
		}
	}
}
