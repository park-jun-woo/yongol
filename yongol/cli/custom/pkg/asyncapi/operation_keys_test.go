//ff:func feature=asyncapi type=test-helper control=iteration dimension=1
//ff:what operationKeys — 오퍼레이션들의 키
package asyncapi

func operationKeys(ops []*Operation) []string {
	var out []string
	for _, op := range ops {
		out = append(out, op.Key)
	}
	return out
}
