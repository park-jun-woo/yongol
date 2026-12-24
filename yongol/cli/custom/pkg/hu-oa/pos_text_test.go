//ff:func feature=huoa type=test control=sequence
//ff:what posText — file:line:col
package huoa

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPosText(t *testing.T) {
	if got := posText(diagnostic.Pos{File: "api/openapi.yaml", Line: 3, Col: 7}); got != "api/openapi.yaml:3:7" {
		t.Fatal(got)
	}
}
