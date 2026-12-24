//ff:func feature=stmf type=test control=iteration dimension=1
//ff:what codes.yaml 예시 — 코드마다 예시·고치는 법·근거가 있고, example.bad는 Check에서 그 코드를 내고 example.good은 여기서도 stml.Check에서도 아무 진단을 내지 않는다
package stmf

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeExamples(t *testing.T) {
	for _, c := range CodeInfos() {
		is := func(d diagnostic.Diagnostic) bool { return d.Code == c.Code }
		if c.Fix == "" || c.Basis == "" || c.Example.Bad == "" || c.Example.Good == "" {
			t.Errorf("%s: fix %q, basis %q, example %+v", c.Code, c.Fix, c.Basis, c.Example)
			continue
		}
		if bad, _ := checkSource(t, c.Example.Bad); !slices.ContainsFunc(bad, is) {
			t.Errorf("%s: example.bad yields %v", c.Code, bad)
		}
		if good, codes := checkSource(t, c.Example.Good); len(good) != 0 || len(codes) != 0 {
			t.Errorf("%s: example.good yields %v, stml %v", c.Code, good, codes)
		}
	}
}
