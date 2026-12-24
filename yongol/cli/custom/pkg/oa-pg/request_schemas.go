//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what requestSchemas — operation의 application/json 요청 본문이 $ref로 바로 가리키는 components.schemas 스키마들
package oapg

// requestSchemas is the set of components.schemas schemas that some
// operation takes as its JSON request body by a direct $ref. Inline
// bodies and schemas reached only through other schemas are not in it.
func requestSchemas(in *input) map[docSchema]bool {
	out := map[docSchema]bool{}
	for _, o := range operations(in) {
		if o.Op.RequestBody == nil || o.Op.RequestBody.Value == nil {
			continue
		}
		if ref := jsonSchemaRef(o.Op.RequestBody.Value.Content); ref != nil && ref.Ref != "" {
			out[docSchema{o.Doc, refName(ref.Ref)}] = true
		}
	}
	return out
}
