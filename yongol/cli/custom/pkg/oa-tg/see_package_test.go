//ff:func feature=oatg type=test control=sequence
//ff:what seePackage — 별칭의 패키지 경로, 선언하지 않은 별칭은 ""
package oatg

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestSeePackage(t *testing.T) {
	d := &ast.Document{Sees: []ast.See{{Alias: "a", Package: "x/a"}, {Alias: "b", Package: "x/b"}}}
	if seePackage(d, "b") != "x/b" || seePackage(d, "c") != "" {
		t.Fatal(seePackage(d, "b"))
	}
}
