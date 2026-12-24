//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what requestBodyFields — 요청 본문의 property를 중첩·allOf까지, 여러 본문이 쓰는 component는 한 번, 응답 본문은 빼고
package openapi

import (
	"slices"
	"testing"
)

func TestRequestBodyFields(t *testing.T) {
	src := "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    post:\n      operationId: A\n      requestBody:\n        content:\n          application/json:\n            schema: {$ref: '#/components/schemas/In'}\n      responses:\n        \"200\":\n          description: ok\n          content:\n            application/json:\n              schema: {type: object, properties: {out: {type: string}}}\n    put:\n      operationId: B\n      requestBody:\n        content:\n          application/json:\n            schema: {$ref: '#/components/schemas/In'}\n      responses:\n        \"200\": {description: ok}\ncomponents:\n  schemas:\n    In:\n      allOf:\n        - type: object\n          properties:\n            name: {type: string}\n            tags: {type: array, items: {type: string}}\n"
	doc, ds := Parse("api.yaml", []byte(src))
	expectNoDiags(t, "doc", ds)
	var names []string
	for _, f := range requestBodyFields(doc.T) {
		names = append(names, f.name)
	}
	if !slices.Equal(names, []string{"name", "tags"}) {
		t.Errorf("got %v", names)
	}
}
