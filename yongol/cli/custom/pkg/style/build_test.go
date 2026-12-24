//ff:func feature=style type=test control=iteration dimension=1
//ff:what Build 시험(가짜 CLI) — nil·시트 없음은 nil, CLI 없음은 CSL-007 lint, 앱 시트를 빌드해 위치 순·중복 없이 CSV-010/011/012, NODE_PATH 전달
package style

import (
	"path/filepath"
	"testing"
	"time"
)

func TestBuild(t *testing.T) {
	shared := "@import \"tailwindcss\";\n\n@layer components {\n  .b { @apply foo:px-2 bg-nosuch; }\n  .a { @apply px-4 bg-nosuch; }\n}\n"
	clean := "@import \"tailwindcss\";\n\n@layer components {\n  .a { @apply px-4; }\n}\n"
	rejects := bdFailIf("bg-nosuch", "Cannot apply unknown utility class `bg-nosuch`") +
		bdFailIf("foo:px-2", "Cannot apply utility class `foo:px-2` because the `foo` variant does not exist.")
	nodeModules := filepath.Join(t.TempDir(), "node_modules")
	cli := filepath.Join(nodeModules, ".bin", "tailwindcss")
	cases := []struct {
		name string
		set  *Set
		tw   Tailwind
		want []string
		msg  string
	}{
		{"nil set", nil, Tailwind{CLI: cli}, nil, ""},
		{"no sheet", &Set{Dir: t.TempDir()}, Tailwind{CLI: cli}, nil, ""},
		{"no CLI", bdSet(t, shared), Tailwind{}, []string{"CSL-007 0:0"}, "Tailwind CLI not given"},
		{"clean", bdSet(t, clean), Tailwind{CLI: bdFakeCLI(t, rejects)}, nil, ""},
		{"rejected utilities", bdSet(t, shared), Tailwind{CLI: bdFakeCLI(t, rejects)}, []string{"CSV-010 4:15", "CSV-010 4:24", "CSV-010 5:20"}, "the `foo` variant does not exist"},
		{"build error", bdSet(t, clean), Tailwind{CLI: bdFakeCLI(t, "fail 'unexpected token'")}, []string{"CSV-011 0:0"}, "tailwindcss: unexpected token"},
		{"missing CLI", bdSet(t, clean), Tailwind{CLI: filepath.Join(t.TempDir(), "missing")}, []string{"CSV-012 0:0"}, "tailwindcss could not run"},
		{"timeout", bdSet(t, clean), Tailwind{CLI: bdFakeCLI(t, "exec sleep 10"), Timeout: 100 * time.Millisecond}, []string{"CSV-012 0:0"}, "timed out after 100ms"},
		{"workspace not written", &Set{Dir: "/specs", Shared: &Sheet{File: "/specs"}}, Tailwind{CLI: cli}, []string{"CSV-012 0:0"}, "is a directory"},
		{"default NODE_PATH", bdSet(t, clean), Tailwind{CLI: bdFakeCLI(t, "[ \"$NODE_PATH\" = \"${0%/*/*}\" ] || fail \"NODE_PATH=$NODE_PATH\"")}, nil, ""},
		{"given NODE_PATH", bdSet(t, clean), Tailwind{CLI: bdFakeCLI(t, "[ \"$NODE_PATH\" = /given/node_modules ] || fail \"NODE_PATH=$NODE_PATH\""), NodePath: "/given/node_modules"}, nil, ""},
		{"wrong NODE_PATH", bdSet(t, clean), Tailwind{CLI: bdFakeCLI(t, "[ \"$NODE_PATH\" = /given/node_modules ] || fail \"NODE_PATH=$NODE_PATH\""), NodePath: "/wrong"}, []string{"CSV-011 0:0"}, "NODE_PATH=/wrong"},
	}
	for _, tc := range cases {
		got := Build(tc.set, tc.tw)
		expectDiags(t, got, tc.want...)
		bdMessage(t, got, 0, tc.msg)
	}
}
