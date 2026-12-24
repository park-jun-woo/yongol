//ff:func feature=hurl type=test control=sequence
//ff:what variableUses — URL·헤더·JSON 값·술어·옵션의 {{변수}}와 variable 질의 이름을 모으고 함수 {{newUuid}}는 뺀다
package hurl

import (
	"maps"
	"slices"
	"testing"
)

func TestVariableUses(t *testing.T) {
	src := `POST {{host}}/a/{{id}}
Authorization: Bearer {{token}}
[Options]
variable: x={{seed}}
{ "k": {{val}}, "s": "n-{{newUuid}}-{{str}}" }
HTTP 200
[Asserts]
jsonpath "$.v" == {{want}}
variable "plain" exists
`
	f, diags := Parse("tests/a.hurl", []byte(src))
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	got := slices.Sorted(maps.Keys(variableUses(f.Entries)))
	if !slices.Equal(got, []string{"host", "id", "plain", "seed", "str", "token", "val", "want"}) {
		t.Errorf("uses = %v", got)
	}
	if got := variableUses(nil); len(got) != 0 {
		t.Errorf("nil: %v", got)
	}
}
