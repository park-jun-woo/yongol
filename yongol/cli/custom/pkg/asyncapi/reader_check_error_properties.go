//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkErrorProperties — 거절 메시지의 속성마다 생성 코드가 채울 수 있는 것인지 사안 AAV012로 판정한다
package asyncapi

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/asyncapi/internal/asyncapi"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func (r *reader) checkErrorProperties(m *Message) {
	for i := range m.Payload.Properties {
		p := &m.Payload.Properties[i]
		ctx := tangine.NewContext()
		ctx.Set("const", p.Const != nil)
		ctx.Set("declared", fmt.Sprintf("%s:%s", p.Name, text(find(p.node, "type").val)))
		ctx.Set("constrained", p.constrained())
		ctx.Set("correlated", m.CorrelationID != nil && m.CorrelationID.Property == p.Name)
		ctx.Set("required", p.Required)
		if score, _ := policy.CheckingAAV012(ctx, nil); score <= 0 {
			continue
		}
		r.diags = append(r.diags, errorPropertyDiagnostic(m, p))
	}
}
