//ff:func feature=style type=test control=iteration dimension=1
//ff:what Build 시험(가짜 CLI) — 거부된 유틸리티를 지울 때 원본 시트 파일·모델은 그대로, @apply가 모두 비면 문장째 지워 빈 @apply 오류가 나지 않는다
package style

import (
	"os"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestBuildOriginal(t *testing.T) {
	src := "@import \"tailwindcss\";\n\n@layer components {\n  .a { @apply bg-nosuch; }\n  .b { @apply px-4 bg-nosuch; }\n}\n"
	set := bdSet(t, src)
	cli := bdFakeCLI(t, bdFailIf("bg-nosuch", "Cannot apply unknown utility class `bg-nosuch`")+
		"if grep -qE '@apply *;' \"$in\"; then fail 'empty @apply'; fi\n")
	got := Build(set, Tailwind{CLI: cli})
	expectDiags(t, got, "CSV-010 4:15", "CSV-010 5:20")
	for _, d := range got {
		if d.File != set.Shared.File || d.Level != diagnostic.LevelCheck || d.Message != "tailwindcss: Cannot apply unknown utility class `bg-nosuch`" {
			t.Errorf("diagnostic %+v", d)
		}
	}
	data, err := os.ReadFile(set.Shared.File)
	if err != nil || string(data) != src {
		t.Errorf("original sheet changed: %q, %v", data, err)
	}
	if string(set.Shared.src) != src || set.Shared.Components[0].Utilities[0].Text != "bg-nosuch" {
		t.Errorf("sheet model changed: %q", set.Shared.src)
	}
}
