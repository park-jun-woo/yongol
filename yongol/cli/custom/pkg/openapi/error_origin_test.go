//ff:func feature=openapi type=test control=sequence
//ff:what errorOrigin — 구조체 포인터가 아니거나 nil이면 nil, 아니면 그 Origin
package openapi

import (
	"errors"
	"syscall"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestErrorOrigin(t *testing.T) {
	if errorOrigin(syscall.Errno(1)) != nil {
		t.Error("non-pointer must give nil")
	}
	if errorOrigin((*openapi3.PathMustStartWithSlashError)(nil)) != nil {
		t.Error("nil pointer must give nil")
	}
	if errorOrigin(errors.New("x")) != nil {
		t.Error("struct without Origin must give nil")
	}
	o := &openapi3.Origin{}
	if errorOrigin(&openapi3.UnresolvedRefError{Ref: "#/x", Origin: o}) != o {
		t.Error("Origin not returned")
	}
}
