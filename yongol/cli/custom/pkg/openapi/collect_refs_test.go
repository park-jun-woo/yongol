//ff:func feature=openapi type=test control=sequence
//ff:what collectRefs — 매핑·시퀀스 깊이까지 값이 ref인 "$ref" 키를 원문 순으로 모은다
package openapi

import (
	"reflect"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCollectRefs(t *testing.T) {
	root := yamlRoot([]byte("- $ref: r\n- k:\n    - {$ref: r, $x: r}\n- $ref: s\n"))
	var got []diagnostic.Pos
	collectRefs("f", root, "r", &got)
	want := []diagnostic.Pos{{File: "f", Line: 1, Col: 3}, {File: "f", Line: 3, Col: 8}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
