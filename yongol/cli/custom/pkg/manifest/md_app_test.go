//ff:func feature=manifest type=test control=sequence
//ff:what mdApp — nil은 빈 App, 값이 있으면 그 값
package manifest

import (
	"testing"
)

func TestMdApp(t *testing.T) {
	if a := mdApp(nil); a.RoutePrefix != "" {
		t.Errorf("nil: got %+v", a)
	}
	if a := mdApp(&App{RoutePrefix: "/admin"}); a.RoutePrefix != "/admin" {
		t.Errorf("declared: got %+v", a)
	}
}
