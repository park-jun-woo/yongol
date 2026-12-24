//ff:func feature=tgmo type=test control=sequence
//ff:what apiKinds — operationId마다 operationKinds, id가 겹치면 app 순 처음 것, id 없는 operation·nil 문서는 빠진다
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestApiKinds(t *testing.T) {
	if got := apiKinds(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil apis: %v", got)
	}
	a, diags := openapi.Parse("api/a.yaml", []byte(`openapi: 3.1.0
info: {title: a, version: "1"}
paths:
  /posts:
    get:
      operationId: Shared
      parameters:
        - {name: id, in: query, schema: {type: integer}}
      responses:
        "200": {description: ok}
    post:
      responses:
        "204": {description: no id}
`))
	if a.T == nil {
		t.Fatalf("parse a: %v", diags)
	}
	b, diags := openapi.Parse("api/b.yaml", []byte(`openapi: 3.1.0
info: {title: b, version: "1"}
paths:
  /items:
    get:
      operationId: Shared
      parameters:
        - {name: id, in: query, schema: {type: string}}
      responses:
        "200": {description: ok}
    delete:
      operationId: DeleteItem
      parameters:
        - {name: item_id, in: query, schema: {type: boolean}}
      responses:
        "204": {description: deleted}
`))
	if b.T == nil {
		t.Fatalf("parse b: %v", diags)
	}
	got := apiKinds(map[string]*openapi.Document{"b": b, "a": a, "c": nil, "d": {File: "api/d.yaml"}})
	if len(got) != 2 {
		t.Fatalf("ids: %v", got)
	}
	if got["Shared"].Request["id"] != valueInteger || got["Shared"].Query["id"] != valueInteger {
		t.Fatalf("Shared from app a: %+v", got["Shared"])
	}
	if got["DeleteItem"].Request["itemid"] != valueBool {
		t.Fatalf("DeleteItem: %+v", got["DeleteItem"])
	}
	if _, ok := got[""]; ok {
		t.Fatalf("operation without id: %v", got)
	}
}
