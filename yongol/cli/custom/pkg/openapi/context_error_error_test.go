//ff:func feature=openapi type=test control=sequence
//ff:what contextError.Error — 문맥이 붙은 문구를 그대로 준다
package openapi

import (
	"errors"
	"testing"
)

func TestContextErrorError(t *testing.T) {
	e := &contextError{msg: "invalid paths: a", err: errors.New("a")}
	if e.Error() != "invalid paths: a" {
		t.Errorf("got %q", e.Error())
	}
}
