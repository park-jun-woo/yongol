//ff:func feature=style type=test control=iteration dimension=1
//ff:what CodeInfos 예시 시험 — P 코드는 모두 example.bad·fix가 있고, 시트 하나로 된 예시는 bad가 그 코드를 내고 good은 내지 않는다(실제 Parse·Check)
package style

import (
	"slices"
	"testing"
)

func TestCodeInfosExamples(t *testing.T) {
	// files, layouts and CLI runs a single sheet cannot show
	skip := map[string]bool{
		CodeRead: true, CodeNotRead: true, CodeLegacy: true,
		CodeBuildUtility: true, CodeBuildFailed: true, CodeBuildRun: true, CodeBuildSkipped: true,
	}
	for _, c := range CodeInfos() {
		if c.Code[2] == 'P' && (c.Example.Bad == "" || c.Fix == "") {
			t.Errorf("%s: example or fix missing", c.Code)
		}
		if skip[c.Code] {
			continue
		}
		if bad, good := exampleCodes(c.Example.Bad), exampleCodes(c.Example.Good); !slices.Contains(bad, c.Code) || slices.Contains(good, c.Code) {
			t.Errorf("%s: bad example reports %v, good %v", c.Code, bad, good)
		}
	}
}
