//ff:func feature=style type=parser control=sequence
//ff:what parser.report — 오프셋 자리에 check 수준 파싱 진단을 하나 더한다
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// report adds a check-level parse diagnostic at byte offset off.
func (p *parser) report(off int, code, message, advice string) {
	p.diags = append(p.diags, diagnostic.Diagnostic{Pos: p.sheet.pos(off), Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: code, Message: message, Advice: advice})
}
