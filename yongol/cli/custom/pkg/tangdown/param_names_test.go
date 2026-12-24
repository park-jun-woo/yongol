//ff:func feature=tangdown type=test control=sequence
//ff:what paramNames — 매개변수가 없으면 nil, 있으면 이름들을 순서대로
package tangdown

import (
	"slices"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestParamNames(t *testing.T) {
	if got := paramNames(nil); got != nil {
		t.Errorf("none: %q", got)
	}
	got := paramNames([]tangine.Param{{Name: "code", Type: "int64"}, {Name: "message", Type: "string"}})
	if !slices.Equal(got, []string{"code", "message"}) {
		t.Errorf("params: %q", got)
	}
}
