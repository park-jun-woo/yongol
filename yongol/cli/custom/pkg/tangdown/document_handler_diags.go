//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what Document.handlerDiags — 처리기 문서: 요청 루트(YGV-036), 없는 message 필드(YGV-038), 응답·발행 do(YGV-037·039)
package tangdown

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// handlerDiags checks d, the handler document of topic t: the context
// paths it reads (handlerRefDiags) and its do statements
// (handlerExecDiags).
func (d *Document) handlerDiags(t features.Topic) []diagnostic.Diagnostic {
	fields := messageKeys(t.Message)
	var out []diagnostic.Diagnostic
	for _, r := range d.references() {
		out = append(out, d.handlerRefDiags(r, t, fields)...)
	}
	for _, e := range d.execs() {
		out = append(out, d.handlerExecDiags(e)...)
	}
	return out
}
