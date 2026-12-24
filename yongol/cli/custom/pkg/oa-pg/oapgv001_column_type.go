//ff:func feature=oapg type=rule control=iteration dimension=1
//ff:what OAPGV-001 — 테이블을 가리키는 components.schemas 스키마의 속성 type·format이 같은 이름 열의 타입과 맞는지 본다(구 XDO-77)
package oapg

// oapgv001ColumnType compares, app by app, every components.schemas
// schema that names a DDL table (tableSchemas) with that table's columns
// (schemaFindings).
func oapgv001ColumnType(in *input) []finding {
	var out []finding
	for _, ts := range tableSchemas(in, true) {
		out = append(out, schemaFindings(ts.Doc, ts.Name, ts.Schema, ts.Tables)...)
	}
	return out
}
