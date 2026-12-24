//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestFuncs — TANGDOWN 호출 계약과 실행 함수 형식을 확인한다
package cli

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestFuncs(t *testing.T) {
	for name, entry := range Funcs {
		if _, ok := entry.Fn.(func(tangine.Context, tangine.Backing) error); !ok {
			t.Errorf("%s: expected a DoFunc", name)
		}
		if _, err := tangine.ParseUsage(entry.Usage); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
