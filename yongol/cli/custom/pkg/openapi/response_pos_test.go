//ff:func feature=openapi type=test control=sequence
//ff:what responsePos — 응답 키 자리, 없으면 응답 값의 자리, 그것도 없으면 파일
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestResponsePos(t *testing.T) {
	key := &openapi3.Origin{Key: &openapi3.Location{File: "a.yaml", Line: 3, Column: 5}}
	val := &openapi3.Origin{Key: &openapi3.Location{File: "a.yaml", Line: 9, Column: 7}}
	if got := responsePos("a.yaml", &openapi3.ResponseRef{Origin: key, Value: &openapi3.Response{Origin: val}}); got != (diagnostic.Pos{File: "a.yaml", Line: 3, Col: 5}) {
		t.Errorf("ref key: %v", got)
	}
	if got := responsePos("a.yaml", &openapi3.ResponseRef{Value: &openapi3.Response{Origin: val}}); got != (diagnostic.Pos{File: "a.yaml", Line: 9, Col: 7}) {
		t.Errorf("value: %v", got)
	}
	if got := responsePos("a.yaml", &openapi3.ResponseRef{}); got != (diagnostic.Pos{File: "a.yaml"}) {
		t.Errorf("none: %v", got)
	}
}
