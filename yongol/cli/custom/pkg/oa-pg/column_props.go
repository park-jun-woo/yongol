//ff:func feature=oapg type=util control=iteration dimension=3
//ff:what columnProps — 테이블을 가리키는 스키마마다 인라인 속성과 같은 이름 열의 짝을 모은다($ref 속성·열이 없는 속성은 넘긴다)
package oapg

// columnProps pairs, schema by schema (tableSchemas) and property by
// property, every inline property with the column of the same name of
// each table of that name. Properties written as a $ref and properties
// that are no column are left out.
func columnProps(in *input) []columnProp {
	var out []columnProp
	for _, ts := range tableSchemas(in, true) {
		for _, prop := range sortedKeys(ts.Schema.Properties) {
			p := ts.Schema.Properties[prop]
			if p == nil || p.Ref != "" || p.Value == nil {
				continue
			}
			for _, t := range ts.Tables {
				if c, ok := columnOf(t, prop); ok {
					out = append(out, columnProp{Doc: ts.Doc, Schema: ts.Name, Prop: prop, S: p.Value, Table: t, Column: c})
				}
			}
		}
	}
	return out
}
