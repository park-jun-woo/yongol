//ff:func feature=generate type=generator control=sequence
//ff:what asyncMessageFor — 메시지와 생성 코드가 채울 const 속성 후보에서 async.NewMessage의 인자를 만든다
package generate

import "github.com/park-jun-woo/yongol/pkg/asyncapi"

// asyncMessageFor describes m; the const properties among fill are those
// the generated code writes on its own.
func asyncMessageFor(m *asyncapi.Message, fill []asyncapi.Property) asyncMessageData {
	d := asyncMessageData{Name: m.Key, Consts: asyncConsts(fill), Schema: string(m.Payload.Schema)}
	if m.CorrelationID != nil {
		d.Correlation = m.CorrelationID.Property
	}
	return d
}
