//ff:func feature=tangdown type=test control=sequence
//ff:what CheckFuncs — yongol/oidc는 프로젝트가 가질 때만 있고, 있으면 do의 이름과 입력을 대조한다(YGV-034)
package tangdown

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestCheckFuncsOIDC(t *testing.T) {
	s, diags := ParseDir(writeOIDCDoc(t, "Finish"), "ko")
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	host := []custom.Package{{Path: PathOIDC, Funcs: []custom.Func{{Name: "Finish", Kind: custom.KindDo, In: []string{"code", "state"}, Out: []string{"identity"}, UsageKnown: true}}}}
	if got := CheckFuncs(s, host); len(got) != 0 {
		t.Errorf("declared: %v", got)
	}
	if got := CheckFuncs(s, nil); len(got) != 1 || got[0].Code != CodeFuncs || !strings.Contains(got[0].Message, "manifest.yaml has no backend.auth.oidc") {
		t.Errorf("no block: %v", got)
	}
	s, _ = ParseDir(writeOIDCDoc(t, "Ghost"), "ko")
	if got := CheckFuncs(s, host); len(got) != 1 || !strings.Contains(got[0].Message, "Ghost") {
		t.Errorf("unknown do: %v", got)
	}
}
