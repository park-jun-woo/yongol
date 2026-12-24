//ff:func feature=oatg type=test control=sequence
//ff:what operations — app 이름 순으로 잇고, nil 문서와 모델 없는 문서는 건너뛴다
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestOperations(t *testing.T) {
	one := parseAPI(t, "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: GetA\n      responses:\n        \"200\": {description: ok}\n")
	got := operations(map[string]*openapi.Document{"z": one, "admin": one, "nil": nil, "empty": {}})
	if len(got) != 2 || got[0].App != "admin" || got[1].App != "z" || got[1].ID != "GetA" {
		t.Fatalf("%+v", got)
	}
	if got := operations(nil); got != nil {
		t.Fatalf("nil: %+v", got)
	}
}
