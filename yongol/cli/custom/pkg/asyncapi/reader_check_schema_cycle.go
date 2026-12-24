//ff:func feature=asyncapi type=rule control=sequence
//ff:what reader.checkSchemaCycle — 같은 값을 두고 자기 자신으로 돌아오는 components.schemas(AAV-002). 속성·항목을 거치는 재귀는 괜찮다
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) checkSchemaCycle(e entry) {
	if r.reaches(e.val, e.val, map[*yaml.Node]bool{}) {
		r.report(CodeRef, e.key, fmt.Sprintf("schema %q refers back to itself without going into a property or an item, so it never resolves", e.key.Value), "")
	}
}
