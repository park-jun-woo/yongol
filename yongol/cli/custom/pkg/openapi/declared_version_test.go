//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what declaredVersion — 최상위 openapi 값과 위치(값, 없으면 첫 키, 빈 파일은 파일), YAML이 아니면 ok=false
package openapi

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDeclaredVersion(t *testing.T) {
	for _, c := range []struct {
		src     string
		version string
		at      diagnostic.Pos
		ok      bool
	}{
		{"openapi: 3.1.0\n", "3.1.0", diagnostic.Pos{File: "a", Line: 1, Col: 10}, true},
		{"info: {}\nopenapi: \"3.0.3\"\n", "3.0.3", diagnostic.Pos{File: "a", Line: 2, Col: 10}, true},
		{"  swagger: \"2.0\"\n", "", diagnostic.Pos{File: "a", Line: 1, Col: 3}, true},
		{"openapi: {v: 3}\n", "", diagnostic.Pos{File: "a", Line: 1, Col: 1}, true},
		{"- openapi\n- 3.1.0\n", "", diagnostic.Pos{File: "a", Line: 1, Col: 1}, true},
		{"", "", diagnostic.Pos{File: "a"}, true},
		{"openapi: [\n", "", diagnostic.Pos{}, false},
	} {
		v, at, ok := declaredVersion("a", []byte(c.src))
		if v != c.version || at != c.at || ok != c.ok {
			t.Errorf("%q: got %q %+v %v", c.src, v, at, ok)
		}
	}
}
