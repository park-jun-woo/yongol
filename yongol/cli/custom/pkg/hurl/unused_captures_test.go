//ff:func feature=hurl type=test control=sequence
//ff:what unusedCaptures — 뒤 항목·같은 응답 단정·variable 질의에서 읽으면 통과, 앞에서만 읽거나 안 읽으면 HUL-002, 자리표시자 이름은 판정 안 함
package hurl

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestUnusedCaptures(t *testing.T) {
	src := `GET {{host}}/a/{{late}}
HTTP 200
[Captures]
late: jsonpath "$.late"
used: jsonpath "$.used"
self: jsonpath "$.self"
byquery: jsonpath "$.q"
{{dyn}}: jsonpath "$.d"
[Asserts]
jsonpath "$.self" == {{self}}

POST {{host}}/b
{ "id": {{used}} }
HTTP 201
[Asserts]
variable "byquery" exists
`
	f, diags := Parse("tests/a.hurl", []byte(src))
	want := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "tests/a.hurl", Line: 4, Col: 1}, Phase: diagnostic.PhaseValidate, Code: CodeUnusedCapture, Level: diagnostic.LevelLint, Message: `captured variable "late" is not used later in the file`, Advice: "use it in a later request or assert of the same file, or remove the capture"}}
	if len(f.Entries) != 2 || !slices.EqualFunc(diags, want, diagnostic.Equal) {
		t.Fatalf("%d entries, %v", len(f.Entries), diags)
	}
	if got := unusedCaptures(&File{Entries: []Entry{{}}}); got != nil {
		t.Errorf("no response: %v", got)
	}
}
