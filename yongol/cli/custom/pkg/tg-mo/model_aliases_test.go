//ff:func feature=tgmo type=test control=sequence
//ff:what modelAliases — yongol/model 참조 별칭만
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestModelAliases(t *testing.T) {
	got := modelAliases(&ast.Document{Sees: []ast.See{{Alias: "모델", Package: "yongol/model"}, {Alias: "m", Package: "yongol/model"}, {Alias: "r", Package: "tangstd/response"}}})
	if len(got) != 2 || !got["모델"] || !got["m"] {
		t.Fatalf("aliases: %v", got)
	}
}
