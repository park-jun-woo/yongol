//ff:func feature=openapi type=test control=sequence
//ff:what leafError — 감싸지 않은 오류는 그대로, 감싼 사슬은 가장 안쪽
package openapi

import (
	"errors"
	"fmt"
	"testing"
)

func TestLeafError(t *testing.T) {
	leaf := errors.New("leaf")
	if leafError(leaf) != leaf {
		t.Error("unwrapped")
	}
	if leafError(fmt.Errorf("a: %w", fmt.Errorf("b: %w", leaf))) != leaf {
		t.Error("wrapped")
	}
}
