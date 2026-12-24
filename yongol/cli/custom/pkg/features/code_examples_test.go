//ff:func feature=features type=test control=iteration dimension=1
//ff:what codes.yaml 예시 — 예시가 있는 코드는 example.bad가 CLI 경로(Parse → Check)에서 그 코드를 내고 example.good은 내지 않는다. P 코드와 규칙 코드는 예시·고치는 법이 다 있다(은퇴 코드는 건너뛴다)
package features

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeExamples(t *testing.T) {
	prose := []string{CodeRead, CodeFolderEmpty, CodeLockChanged, CodeLockUnapproved, CodeLockRemoved, CodeLockTables, CodeFileExt, CodeFolderManifest, CodeFolderStray, CodeFileEmpty}
	for _, c := range CodeInfos() {
		if c.Retired {
			continue
		}
		is := func(d diagnostic.Diagnostic) bool { return d.Code == c.Code }
		if c.Fix == "" || (c.Example.Bad == "" || c.Example.Good == "") != slices.Contains(prose, c.Code) {
			t.Errorf("%s: fix %q, example %+v", c.Code, c.Fix, c.Example)
			continue
		}
		if bad := checkSource(c.Example.Bad); c.Example.Bad != "" && !slices.ContainsFunc(bad, is) {
			t.Errorf("%s: example.bad yields %v", c.Code, bad)
		}
		if good := checkSource(c.Example.Good); slices.ContainsFunc(good, is) {
			t.Errorf("%s: example.good yields %v", c.Code, good)
		}
	}
}
