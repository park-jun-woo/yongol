//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what selectRules — 3.1.0은 그 규칙 세트, 다른 값·빈 값은 규칙 없이 OAP-005 하나(지원 버전을 문구에)
package openapi

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSelectRules(t *testing.T) {
	if rules, ds := selectRules("3.1.0", diagnostic.Pos{}); len(rules) != len(rules310()) || ds != nil {
		t.Errorf("3.1.0: %v %v", rules, ds)
	}
	at := diagnostic.Pos{File: "a", Line: 1, Col: 10}
	for v, msg := range map[string]string{
		"3.0.3": `openapi version "3.0.3" is not supported; yongol reads openapi: 3.1.0`,
		"3.1.1": `openapi version "3.1.1" is not supported; yongol reads openapi: 3.1.0`,
		"":      "openapi version is missing; yongol reads openapi: 3.1.0",
	} {
		rules, ds := selectRules(v, at)
		want := diagnostic.Diagnostic{Pos: at, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeVersion, Message: msg}
		if rules != nil || len(ds) != 1 || ds[0].Pos != want.Pos || ds[0].Code != want.Code || ds[0].Message != want.Message || ds[0].Level != want.Level || ds[0].Phase != want.Phase {
			t.Errorf("%q: %v %v", v, rules, ds)
		}
	}
}
