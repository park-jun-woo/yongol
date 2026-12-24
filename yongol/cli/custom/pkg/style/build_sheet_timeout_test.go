//ff:func feature=style type=test control=sequence
//ff:what buildSheet 시험(시간 초과) — 제한 시간을 넘긴 CLI는 CSV-012 하나이고, 죽은 실행의 오류 원문(signal: killed)이 메시지와 Basis에, 그때까지의 출력도 Basis에 남는다
package style

import (
	"testing"
	"time"
)

func TestBuildSheet_Timeout(t *testing.T) {
	clean := "@import \"tailwindcss\";\n\n@layer components {\n  .a { @apply px-4; }\n}\n"
	set := bdSet(t, clean)
	w := bdWorkspace(t, set)
	cli := bdFakeCLI(t, "echo 'Rebuilding...'\nexec sleep 10")
	got := buildSheet(w, set.Shared, Tailwind{CLI: cli, Timeout: 100 * time.Millisecond})
	expectDiags(t, got, "CSV-012 0:0")
	bdMessage(t, got, 0, "tailwindcss could not run: timed out after 100ms: signal: killed")
	bdBasis(t, got, "timed out after 100ms: signal: killed\nRebuilding...")
}
