//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what payloadFindings — 글자로 적은 메시지 속성(do 인자의 이름)을 payload 스키마와 대조: 모르는 속성, 빠진 required 속성, const나 형이 다른 글자 값(literalFindings)
package asyncapi

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// payloadFindings compares fields, the properties the statement e writes,
// with the payload of m. Generated code fills the const properties and the
// correlation id, so those may be left out. Values written in place are
// compared with the schema too (literalFindings).
func payloadFindings(m *Message, e tangdown.OpExec, fields []ast.DoArg, code, op string) []diagnostic.Diagnostic {
	written := map[string]bool{}
	var out []diagnostic.Diagnostic
	for _, f := range fields {
		written[f.Name] = true
		if keyed(m.Payload, f.Name) == nil {
			pos, _ := e.At(f.NameSpan)
			out = append(out, crossIssue(pos, code, op, fmt.Sprintf("%q is not a property of message %s", f.Name, m.Key), "Use the kebab-case form of a property of the message payload"))
		}
	}
	for _, p := range m.Payload.Properties {
		filled := p.Const != nil || code == CodeAnswer && m.CorrelationID != nil && m.CorrelationID.Property == p.Name
		if p.Required && !filled && !written[p.Key] {
			pos, _ := e.At(e.Exec.Func.Span)
			out = append(out, crossIssue(pos, code, op, fmt.Sprintf("required property %s of message %s is not written", p.Name, m.Key), fmt.Sprintf("Write %s: …", p.Key)))
		}
	}
	return append(out, literalFindings(m, e, fields, code, op)...)
}
