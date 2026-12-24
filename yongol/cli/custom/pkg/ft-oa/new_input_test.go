//ff:func feature=ftoa type=test control=sequence
//ff:what newInput — features op와 OpenAPI operation을 함께 펼친다
package ftoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestNewInput(t *testing.T) {
	f := parseFeatures(t, "features:\n  - id: a\n    name: A\n    desc: a\n    ops:\n      - op: GetA\n        path: GET /a\n        desc: a\n")
	api := parseAPI(t, "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: GetA\n      responses:\n        \"200\": {description: ok}\n")
	in := newInput(f, map[string]*openapi.Document{"shop": api})
	if len(in.Ops) != 1 || in.Ops[0].ID != "GetA" || len(in.Operations) != 1 || in.Operations[0].ID != "GetA" {
		t.Fatalf("%+v", in)
	}
}
