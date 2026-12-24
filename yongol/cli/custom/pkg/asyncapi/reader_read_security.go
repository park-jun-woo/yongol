//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.readSecurity — 서버 security 항목 하나(#/components/securitySchemes/<이름> 또는 그 자리에 적은 스킴)를 서버에 더한다
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) readSecurity(item *yaml.Node) {
	key, body := "", item
	if ref := find(item, "$ref").val; ref != nil {
		r.onlyRef(item)
		name, ok := refUnder(item, "components", "securitySchemes")
		key, body = name, find(find(find(r.root, "components").val, "securitySchemes").val, name).val
		if !ok || body == nil {
			r.report(CodeRef, ref, fmt.Sprintf("security $ref %q must point to #/components/securitySchemes/<name> of this document", text(ref)), "")
			return
		}
	} else {
		r.checkScheme(item)
	}
	server := &r.doc.Servers[0]
	server.Security = append(server.Security, SecurityScheme{Key: key, Type: text(find(body, "type").val), Scheme: text(find(body, "scheme").val), Name: text(find(body, "name").val), Pos: r.pos(item)})
}
