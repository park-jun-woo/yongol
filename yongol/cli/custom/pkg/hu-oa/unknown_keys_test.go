//ff:func feature=huoa type=test control=sequence
//ff:what unknownKeys — 속성 집합에 없는 글자 키마다 키 위치에 하나, 자리표시자 키는 건너뛴다
package huoa

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestUnknownKeys(t *testing.T) {
	b := objectBody(testRequest(t, "POST {{host}}/a\n{ \"a\": 1, \"b\": 2, \"{{c}}\": 3 }\n").Request)
	got := unknownKeys(b, map[string]*openapi3.SchemaRef{"a": {}}, "Op", true, 2)
	if len(got) != 1 || got[0].Pos.Line != 2 || got[0].Pos.Col != 11 || !strings.Contains(got[0].Message, `"b" is not a property of the request schema of Op`) {
		t.Fatalf("%+v", got)
	}
}
