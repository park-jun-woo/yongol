//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.readComponents — components의 보안 스킴·스키마를 보고 메시지를 읽어 둔다. 쓰이지 않는 것도 본다
package asyncapi

func (r *reader) readComponents() {
	components := find(r.root, "components").val
	r.checkFields(components, "components")
	for _, e := range entries(find(components, "securitySchemes").val) {
		if r.inPlace(e.val, "a component security scheme") {
			r.checkScheme(e.val)
		}
	}
	schemas := entries(find(components, "schemas").val)
	for _, e := range schemas {
		r.checkSchema(e.val)
	}
	for _, e := range schemas {
		r.checkSchemaCycle(e)
	}
	for _, e := range entries(find(components, "messages").val) {
		if r.inPlace(e.val, "a component message") {
			r.messages[e.key.Value] = r.readMessage(e)
		}
	}
}
