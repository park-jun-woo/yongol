//ff:func feature=oatg type=test control=sequence
//ff:what unknownKeys — 응답 스키마 속성과 fold로 맞지 않는 키마다 그 키 위치에 발견 하나
package oatg

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestUnknownKeys(t *testing.T) {
	ops := testOps(t)
	a := answer{Op: &ops[1], Func: "JSON", Status: 201, Keys: []key{{Name: "user-id"}, {Name: "tilte", Pos: diagnostic.Pos{Line: 3}}}}
	got := unknownKeys(a, map[string]*openapi3.SchemaRef{"user_id": {}})
	if len(got) != 1 || got[0].Pos.Line != 3 || !strings.Contains(got[0].Message, `response key "tilte" is not a property of the 201 response schema of CreatePost (POST /posts)`) {
		t.Fatalf("%+v", got)
	}
}
