//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what requestColumnProps — columnProps 가운데 요청 본문이 $ref로 가리키는 스키마(같은 app)의 것만
package oapg

// requestColumnProps keeps the pairs of columnProps whose schema some
// operation of the same app takes as its JSON request body by a $ref
// (requestSchemas): the properties a client sends and the generated
// server writes.
func requestColumnProps(in *input) []columnProp {
	req := requestSchemas(in)
	var out []columnProp
	for _, cp := range columnProps(in) {
		if req[docSchema{cp.Doc, cp.Schema}] {
			out = append(out, cp)
		}
	}
	return out
}
