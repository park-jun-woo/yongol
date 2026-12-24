//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what schemaRoots — components.schemas(이름 차례) 다음 operation 요청·응답 본문 스키마
package openapi

import (
	"slices"
	"testing"
)

func TestSchemaRoots(t *testing.T) {
	src := "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    post:\n      operationId: A\n      requestBody:\n        content:\n          application/json:\n            schema: {type: object, title: req}\n      responses:\n        \"200\":\n          description: ok\n          content:\n            application/json:\n              schema: {type: object, title: res}\ncomponents:\n  schemas:\n    B: {type: object, title: b}\n    A: {type: object, title: a}\n"
	doc, ds := Parse("api.yaml", []byte(src))
	expectNoDiags(t, "doc", ds)
	var titles []string
	for _, r := range schemaRoots(doc.T) {
		titles = append(titles, r.Value.Title)
	}
	if !slices.Equal(titles, []string{"a", "b", "req", "res"}) {
		t.Errorf("got %v", titles)
	}
}
