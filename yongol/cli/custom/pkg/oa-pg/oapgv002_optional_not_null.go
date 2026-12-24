//ff:func feature=oapg type=rule control=iteration dimension=1
//ff:what OAPGV-002 — 요청 본문이 테이블을 가리키는 스키마($ref)일 때 선택 속성의 열이 NOT NULL·DEFAULT 없음이면 진단한다(구 XDO-75)
package oapg

// oapgv002OptionalNotNull reports, operation by operation, a JSON request
// body that is a $ref to a components.schemas schema naming a DDL table
// (tableName) and leaves a property optional whose column needs a value
// (optionalFindings).
func oapgv002OptionalNotNull(in *input) []finding {
	var out []finding
	for _, o := range operations(in) {
		if o.Op.RequestBody == nil || o.Op.RequestBody.Value == nil {
			continue
		}
		ref := jsonSchemaRef(o.Op.RequestBody.Value.Content)
		if ref == nil || ref.Ref == "" {
			continue
		}
		name := refName(ref.Ref)
		out = append(out, optionalFindings(o, name, ref.Value, in.Tables[tableName(name)])...)
	}
	return out
}
