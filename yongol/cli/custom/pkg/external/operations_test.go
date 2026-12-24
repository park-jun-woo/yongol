//ff:func feature=external type=test control=sequence
//ff:what operations 시험 — 이름 겹침, Funcs, JSON 아닌 필수 본문, base-url-env 겹침은 까닭과 함께 건너뛰고, 매개변수와 겹친 본문 속성은 body 하나로
package external

import (
	"strings"
	"testing"
)

// TestOperationsSkip checks the reasons an operation is skipped and that
// the rest is still generated.
func TestOperationsSkip(t *testing.T) {
	doc, err := loadDoc([]byte(`
openapi: "3.0.3"
info: {title: T, version: "1"}
paths:
  /a:
    get: {operationId: getA, responses: {"200": {description: ok}}}
    post: {operationId: get_a, responses: {"200": {description: ok}}}
  /b:
    get: {operationId: funcs, responses: {"200": {description: ok}}}
    post:
      operationId: upload
      requestBody:
        required: true
        content: {multipart/form-data: {schema: {type: object}}}
      responses: {"200": {description: ok}}
  /c/{base-url-env}:
    get:
      operationId: getC
      parameters: [{name: base-url-env, in: path, required: true, schema: {type: string}}]
      responses: {"200": {description: ok}}
  /d:
    post:
      operationId: postD
      parameters: [{name: name, in: query, schema: {type: string}}]
      requestBody:
        content: {application/json: {schema: {type: object, properties: {name: {type: string}}}}}
      responses: {"200": {description: ok, content: {application/json: {schema: {type: object}}}}}
`))
	if err != nil {
		t.Fatal(err)
	}
	ops, skipped := operations(doc)
	if len(ops) != 2 || ops[0].Name != "GetA" || ops[1].Name != "PostD" {
		t.Fatalf("ops = %+v", ops)
	}
	if p := ops[1].Params; len(p) != 2 || p[1].In != "json" || p[1].Input != "body" || ops[1].Out != "map[string]any" {
		t.Errorf("PostD params = %+v, out %q", p, ops[1].Out)
	}
	want := []string{
		"POST /a: function GetA or file get_a.go is taken",
		"GET /b: function Funcs or file funcs.go is taken",
		"POST /b: required request body is not JSON",
		`GET /c/{base-url-env}: two inputs are named "base-url-env"`,
	}
	if strings.Join(skipped, "\n") != strings.Join(want, "\n") {
		t.Errorf("skipped =\n%s\nwant\n%s", strings.Join(skipped, "\n"), strings.Join(want, "\n"))
	}
}
