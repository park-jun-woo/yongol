//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what codes — 코드 상수 전부가 진단 코드 규격(<두 글자><P|V|L>-<세 자리>)과 수준(P·V는 check, L은 lint)에 맞고 서로 겹치지 않는다
package openapi

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodes(t *testing.T) {
	seen := map[string]bool{}
	lint := map[string]bool{CodePasswordMinLength: true, CodeEmailFormat: true}
	for _, code := range []string{CodeRead, CodeSyntax, CodeRef, CodeLoad, CodeVersion, CodeSpec, CodeUnknownExtension, CodePathParamRepeat, CodePathParamConflict, CodeRequiredUndeclared, CodeErrorBodyMissing, CodeErrorBodyFields, CodePasswordMinLength, CodeEmailFormat} {
		level := diagnostic.LevelCheck
		if lint[code] {
			level = diagnostic.LevelLint
		}
		if err := diagnostic.CheckCode(code, level); err != nil || code[:2] != "OA" || seen[code] {
			t.Errorf("code %s: err %v, prefix %q, seen before %v", code, err, code[:2], seen[code])
		}
		seen[code] = true
	}
}
