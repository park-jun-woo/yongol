//ff:func feature=oatg type=test control=sequence
//ff:what missingRequired — required 이름 가운데 fold로 맞는 키가 없는 것마다 응답 함수 위치에 발견 하나
package oatg

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMissingRequired(t *testing.T) {
	ops := testOps(t)
	a := answer{Op: &ops[1], Func: "JSON", Status: 201, Keys: []key{{Name: "user-id"}}, Pos: diagnostic.Pos{Line: 9}}
	got := missingRequired(a, schemaOf(t, `{"required": ["user_id", "title"]}`))
	if len(got) != 1 || got[0].Pos.Line != 9 || !strings.Contains(got[0].Message, `response.JSON leaves out "title", required by the 201 response schema of CreatePost (POST /posts)`) {
		t.Fatalf("%+v", got)
	}
}
