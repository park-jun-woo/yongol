//ff:func feature=tangdown type=rule control=selection
//ff:what Document.handlerRefDiags — 처리기 문서의 맥락 경로 하나: 요청 루트면 YGV-036, 구독 message에 없는 필드면 YGV-038
package tangdown

import (
	"fmt"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/features"
	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// handlerRefDiags checks one context path r read by the handler document
// d of topic t, whose message fields (kebab-case) are fields.
func (d *Document) handlerRefDiags(r Reference, t features.Topic, fields map[string]bool) []diagnostic.Diagnostic {
	switch {
	case judge(policy.CheckingYGV036, map[string]any{
		"handler":     true,
		"root":        r.Steps[0],
		"requestRoot": slices.Contains(handlerClosedRoots, r.Steps[0]),
	}):
		return []diagnostic.Diagnostic{d.crossDiag(CodeHandlerRoot, posSpan(r.Pos), fmt.Sprintf("handler %q reads %q (in %s of %q); a handler runs for a queue message and reads only message", t.Handle, r.Steps[0], r.Site, r.Owner), "Read the message fields; put what the handler needs into the published message")}
	case len(r.Steps) > 1 && judge(policy.CheckingYGV038, map[string]any{"root": r.Steps[0], "known": fields[r.Steps[1]]}):
		return []diagnostic.Diagnostic{d.crossDiag(CodeMessageField, posSpan(r.Pos), fmt.Sprintf("message field %q (in %s of %q) is not in the message of topic %q %s", r.Steps[1], r.Site, r.Owner, t.Topic, keyList(fields)), "Read a field of the topic's message, or add it to the message of the publish and of the topic")}
	}
	return nil
}
