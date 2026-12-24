//ff:func feature=openapi type=test control=sequence
//ff:what originPos — Origin 키가 있으면 그 위치, 없으면 파일만
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestOriginPos(t *testing.T) {
	if got := originPos("a.yaml", nil); got != (diagnostic.Pos{File: "a.yaml"}) {
		t.Errorf("nil origin: %v", got)
	}
	if got := originPos("a.yaml", &openapi3.Origin{}); got != (diagnostic.Pos{File: "a.yaml"}) {
		t.Errorf("no key: %v", got)
	}
	o := &openapi3.Origin{Key: &openapi3.Location{File: "b.yaml", Line: 3, Column: 5}}
	if got := originPos("a.yaml", o); got != (diagnostic.Pos{File: "b.yaml", Line: 3, Col: 5}) {
		t.Errorf("key: %v", got)
	}
}
