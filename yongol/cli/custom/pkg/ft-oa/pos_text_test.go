//ff:func feature=ftoa type=test control=sequence
//ff:what posText — 파일:줄:열
package ftoa

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPosText(t *testing.T) {
	if got := posText(diagnostic.Pos{File: "features.yaml", Line: 3, Col: 9}); got != "features.yaml:3:9" {
		t.Fatal(got)
	}
}
