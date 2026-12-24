//ff:func feature=openapi type=test control=sequence
//ff:what extensionWalker.keyPos — Origin 없으면 파일, 키 위치 있으면 키, 없으면 요소, 요소도 없으면 파일
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestExtensionWalkerKeyPos(t *testing.T) {
	w := newWalker()
	file := diagnostic.Pos{File: "f.yaml"}
	if got := w.keyPos(nil, "k"); got != file {
		t.Errorf("nil origin: %+v", got)
	}
	o := extOrigin(4, "k")
	if got := w.keyPos(o, "k"); got != (diagnostic.Pos{File: "f.yaml", Line: 5, Col: 3}) {
		t.Errorf("field: %+v", got)
	}
	if got := w.keyPos(o, "other"); got != (diagnostic.Pos{File: "f.yaml", Line: 4, Col: 1}) {
		t.Errorf("element: %+v", got)
	}
	if got := w.keyPos(&openapi3.Origin{}, "other"); got != file {
		t.Errorf("no key: %+v", got)
	}
}
