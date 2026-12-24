//ff:func feature=ftoa type=util control=sequence
//ff:what publicMismatch — public과 실효 보안이 어긋난 짝의 finding(어느 쪽으로 어긋났는지에 따라 메시지·조언)
package ftoa

import "fmt"

// publicMismatch is the finding for an operation o whose features op op
// disagrees with its effective security. It is reported at the
// operation's security (else its method key); the message gives the
// features position.
func publicMismatch(o operation, op featureOp) finding {
	pos := fieldPos(o.Op, "security")
	if op.Public {
		return finding{Pos: pos, Message: fmt.Sprintf("features op %q is public: true (%s), but OpenAPI operation %s requires security", op.ID, posText(op.PublicAt), opLabel(o)), Advice: "Write security: [] on the operation, or drop public: true from the op"}
	}
	return finding{Pos: pos, Message: fmt.Sprintf("OpenAPI operation %s needs no security, but features op %q (%s) is not public", opLabel(o), op.ID, posText(op.At)), Advice: "Write public: true on the op, or give the operation a security requirement (or drop security: [] to inherit the document's)"}
}
