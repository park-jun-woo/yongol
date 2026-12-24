//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.checkVersion — asyncapi 값이 3.1.0이 아니면 AAP-006 하나만 내고 끝낸다
package asyncapi

import "fmt"

// supportedVersion is the AsyncAPI version yongol has the schema and the
// rules of.
const supportedVersion = "3.1.0"

func (r *reader) checkVersion() {
	v := find(r.root, "asyncapi").val
	if text(v) == supportedVersion {
		return
	}
	msg := "the document has no asyncapi version"
	if v != nil {
		msg = fmt.Sprintf("asyncapi version %q is not supported", v.Value)
	}
	r.report(CodeVersion, or(v, r.root), msg, "Write asyncapi: "+supportedVersion)
}
