//ff:func feature=style type=test control=iteration dimension=1
//ff:what 코드 상수 — 파싱·빌드 진단 코드가 모두 <CS><P|V|L>-<세 자리> 꼴이고 글자가 내는 수준과 맞는다(diagnostic.CheckCode)
package style

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodes(t *testing.T) {
	check, lint := diagnostic.LevelCheck, diagnostic.LevelLint
	codes := map[string]diagnostic.Level{
		CodeRead: check, CodeSyntax: check, CodeStatement: check, CodeImport: check,
		CodeTheme: check, CodeSelector: check, CodeComponent: check, CodeVariant: check,
		CodeLegacy: lint, CodeEmptyApply: check, CodeNotRead: check,
		CodeBuildUtility: check, CodeBuildSkipped: lint, CodeBuildFailed: check, CodeBuildRun: check,
	}
	if len(codes) != 15 {
		t.Fatalf("codes are not distinct: %d", len(codes))
	}
	for code, level := range codes {
		if err := diagnostic.CheckCode(code, level); err != nil {
			t.Error(err)
		}
	}
}
