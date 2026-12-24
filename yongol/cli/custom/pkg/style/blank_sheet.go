//ff:func feature=style type=util control=iteration dimension=2
//ff:what blankSheet — 시트 사본 하나에서 유틸리티를 지우고, @apply가 모두 비면 문장째 지운다
package style

import (
	"bytes"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// blankSheet blanks the occurrences of text in buf, the copy of s. When
// every utility of a component's @apply is blank, the whole @apply
// statement is blanked too: Tailwind rejects an empty @apply.
func blankSheet(buf []byte, s *Sheet, text, message string) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, c := range s.Components {
		for _, u := range c.Utilities {
			if !judge(policy.CheckingCSV010, map[string]any{"text": u.Text, "rejected": text, "blank": buf[u.off] == ' '}) {
				continue
			}
			copy(buf[u.off:], bytes.Repeat([]byte(" "), len(u.Text)))
			diags = append(diags, diagnostic.Diagnostic{Pos: u.Pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeBuildUtility, Message: "tailwindcss: " + message, Advice: "use a utility Tailwind v4 has, or declare the @theme token it needs"})
		}
		blankApply(buf, c)
	}
	return diags
}
