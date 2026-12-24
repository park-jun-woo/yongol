//ff:func feature=openapi type=test control=sequence
//ff:what PosOf — nil이면 빈 Pos, 아니면 파일·줄·열을 옮기고 URL 이스케이프된 파일 이름은 풀며, 스킴 있는 주소는 그대로
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPosOf(t *testing.T) {
	if got := PosOf(nil); got != (diagnostic.Pos{}) {
		t.Errorf("nil: got %+v", got)
	}
	got := PosOf(&openapi3.Location{File: "dir/a%20b.yaml", Line: 4, Column: 9, Name: "x"})
	if got != (diagnostic.Pos{File: "dir/a b.yaml", Line: 4, Col: 9}) {
		t.Errorf("escaped: got %+v", got)
	}
	if got := PosOf(&openapi3.Location{File: "http://h/x.yaml"}); got.File != "http://h/x.yaml" {
		t.Errorf("url: got %+v", got)
	}
	if got := PosOf(&openapi3.Location{File: "%zz"}); got.File != "%zz" {
		t.Errorf("unparsable: got %+v", got)
	}
}
