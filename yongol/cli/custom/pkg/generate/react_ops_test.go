//ff:func feature=generate type=test control=sequence
//ff:what reactOps 시험 — 메서드 대문자, 경로 항목·op 매개변수 병합(op가 덮어씀, 헤더 제외, 형), 요청 본문 필드(allOf 포함), 공개 op
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/stml/react"
)

const reactOpsOpenAPI = `openapi: 3.1.0
info: {title: t, version: "1"}
security: [{bearer: []}]
paths:
  /posts/{id}:
    parameters:
      - {name: id, in: path, required: true, schema: {type: string}}
      - {name: lang, in: query, schema: {type: string}}
    get:
      operationId: GetPost
      security: []
      parameters:
        - {name: id, in: path, required: true, schema: {type: [integer, "null"]}}
        - {name: X-Trace, in: header, schema: {type: string}}
        - {name: full, in: query, schema: {type: boolean}}
      responses:
        "204": {description: ok}
    patch:
      operationId: UpdatePost
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties: {title: {type: string}}
              allOf:
                - {type: object, properties: {body: {type: string}}}
      responses:
        "204": {description: ok}
    delete:
      responses:
        "204": {description: ok}
components:
  securitySchemes:
    bearer: {type: http, scheme: bearer}
`

func TestReactOps(t *testing.T) {
	ops := reactOps(loadOpenAPI(t, reactOpsOpenAPI))
	want := map[string]react.Op{
		"GetPost": {Method: "GET", Path: "/posts/{id}", Public: true, Params: []react.Param{
			{Name: "id", In: "path", Required: true, Type: "integer"},
			{Name: "lang", In: "query", Type: "string"},
			{Name: "full", In: "query", Type: "boolean"},
		}},
		"UpdatePost": {Method: "PATCH", Path: "/posts/{id}", HasBody: true, BodyFields: []string{"body", "title"}, Params: []react.Param{
			{Name: "id", In: "path", Required: true, Type: "string"},
			{Name: "lang", In: "query", Type: "string"},
		}},
	}
	if !reflect.DeepEqual(ops, want) {
		t.Fatalf("got %+v", ops)
	}
}
