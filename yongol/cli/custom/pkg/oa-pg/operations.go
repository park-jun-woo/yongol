//ff:func feature=oapg type=util control=iteration dimension=3
//ff:what operations — app 이름 순·경로 순·메서드 순으로 모든 OpenAPI 문서의 operation을 펼친다(nil 문서·모델은 넘긴다)
package oapg

// operations flattens the operations of every app's document: app name
// order, then route order, then method order. A nil document or one
// without a model (it did not load) is skipped.
func operations(in *input) []operation {
	var out []operation
	for _, app := range sortedKeys(in.APIs) {
		doc := in.APIs[app]
		if doc == nil || doc.T == nil || doc.T.Paths == nil {
			continue
		}
		paths := doc.T.Paths.Map()
		for _, route := range sortedKeys(paths) {
			ops := paths[route].Operations()
			for _, method := range sortedKeys(ops) {
				out = append(out, operation{Doc: doc, ID: ops[method].OperationID, Op: ops[method]})
			}
		}
	}
	return out
}
