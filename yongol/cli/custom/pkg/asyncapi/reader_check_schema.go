//ff:func feature=asyncapi type=rule control=iteration dimension=2
//ff:what reader.checkSchema — payload 스키마를 내려가며 받는 키워드인지(AAV-004), $ref가 #/components/schemas/<이름>인지(AAV-002) 본다
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) checkSchema(n *yaml.Node) {
	if ref := find(n, "$ref").val; ref != nil {
		r.onlyRef(n)
		if r.component(n) == nil {
			r.report(CodeRef, ref, fmt.Sprintf("schema $ref %q must point to #/components/schemas/<name> of this document", text(ref)), "")
		}
		return
	}
	r.checkFields(n, "schema")
	for _, e := range entries(n) {
		for _, sub := range subschemas(e) {
			r.checkSchema(sub.val)
		}
	}
}
