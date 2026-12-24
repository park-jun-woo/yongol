//ff:func feature=style type=test control=sequence
//ff:what Build 시험(실제 Tailwind CLI, YONGOL_TAILWIND_CLI) — 모르는 유틸리티·모르는 변형이 앱 시트의 정확한 위치에 CSV-010로 나온다
package style

import "testing"

func TestBuildTailwindUnknown(t *testing.T) {
	tw := bdTailwind(t)
	src := "@import \"tailwindcss\";\n\n@theme {\n  --color-brand: #1d4ed8;\n}\n\n@layer components {\n  .a { @apply px-4 bg-nosuch; }\n  .b { @apply foo:px-2 bg-nosuch; }\n  .c { @apply bg-brand text-white hover:bg-brand/90; }\n}\n"
	set := bdSet(t, src)
	got := Build(set, tw)
	expectDiags(t, got, "CSV-010 8:20", "CSV-010 9:15", "CSV-010 9:24")
	bdMessage(t, got, 0, "Cannot apply unknown utility class `bg-nosuch`")
	bdMessage(t, got, 1, "Cannot apply utility class `foo:px-2` because the `foo` variant does not exist")
	if got[0].File != set.Shared.File || got[1].File != set.Shared.File {
		t.Errorf("diagnostics not on the app's sheet: %v", got)
	}
}
