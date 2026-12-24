//ff:func feature=style type=test control=iteration dimension=1
//ff:what buildSheet 시험(가짜 CLI) — 성공, 거부된 유틸리티를 지우며 되풀이(CSV-010), CSV-011, CSV-012(실행 불가·사본 쓰기 실패), 실패한 실행의 오류·출력 전체는 Basis
package style

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildSheet(t *testing.T) {
	shared := "@import \"tailwindcss\";\n\n@layer components {\n  .a { @apply px-4 bg-nosuch; }\n  .b { @apply foo:px-2 bg-nosuch; }\n}\n"
	clean := "@import \"tailwindcss\";\n\n@layer components {\n  .a { @apply px-4; }\n}\n"
	unknown := bdFailIf("bg-nosuch", "Cannot apply unknown utility class `bg-nosuch`")
	variant := bdFailIf("foo:px-2", "Cannot apply utility class `foo:px-2` because the `foo` variant does not exist.")
	keep := func(*workspace) {}
	breakWrite := func(w *workspace) {
		file := filepath.Join(w.dir, "file")
		os.WriteFile(file, nil, 0o644)
		extra := &Sheet{}
		w.sheets = append(w.sheets, extra)
		w.path[extra] = filepath.Join(file, "style.css")
	}
	cases := []struct {
		name   string
		src    string
		cli    string
		mutate func(*workspace)
		want   []string
		msg    string
		basis  string
	}{
		{"clean", clean, bdFakeCLI(t, unknown), keep, nil, "", ""},
		{"unknown and variant", shared, bdFakeCLI(t, unknown+variant), keep, []string{"CSV-010 4:20", "CSV-010 5:24", "CSV-010 5:15"}, "tailwindcss: Cannot apply unknown utility class `bg-nosuch`", "exit status 1\n≈ tailwindcss v4.3.5\n\nError:\n┌\n│ Error: Cannot apply unknown utility class `bg-nosuch`\n└"},
		{"variant first", shared, bdFakeCLI(t, variant+unknown), keep, []string{"CSV-010 5:15", "CSV-010 4:20", "CSV-010 5:24"}, "the `foo` variant does not exist", "│ Error: Cannot apply utility class `foo:px-2`"},
		{"no utility named", clean, bdFakeCLI(t, "fail \"Can't resolve 'tailwindcss'\""), keep, []string{"CSV-011 0:0"}, "tailwindcss: Can't resolve 'tailwindcss'", "exit status 1\n≈ tailwindcss v4.3.5"},
		{"utility outside the sheet", clean, bdFakeCLI(t, "fail 'Cannot apply unknown utility class `bg-gone`'"), keep, []string{"CSV-011 0:0"}, "bg-gone", "│ Error: Cannot apply unknown utility class `bg-gone`"},
		{"cannot run", clean, filepath.Join(t.TempDir(), "missing"), keep, []string{"CSV-012 0:0"}, "tailwindcss could not run: ", "no such file or directory"},
		{"copies not written", shared, bdFakeCLI(t, unknown), breakWrite, []string{"CSV-010 4:20", "CSV-010 5:24", "CSV-012 0:0"}, "", "exit status 1\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set := bdSet(t, tc.src)
			w := bdWorkspace(t, set)
			tc.mutate(w)
			got := buildSheet(w, set.Shared, Tailwind{CLI: tc.cli})
			expectDiags(t, got, tc.want...)
			bdMessage(t, got, 0, tc.msg)
			bdBasis(t, got, tc.basis)
		})
	}
}
