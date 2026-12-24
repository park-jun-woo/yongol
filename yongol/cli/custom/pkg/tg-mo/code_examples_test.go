//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what codes.yaml 예시 — 은퇴하지 않은 코드마다 예시·고치는 법·근거가 있고, example.bad는 Check에서 그 코드를 내고 example.good은 아무 진단도 내지 않는다
package tgmo

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeExamples(t *testing.T) {
	for _, c := range CodeInfos() {
		if c.Retired {
			continue
		}
		is := func(d diagnostic.Diagnostic) bool { return d.Code == c.Code }
		if c.Fix == "" || c.Basis == "" || c.Example.Bad == "" || c.Example.Good == "" {
			t.Errorf("%s: fix %q, basis %q, example %+v", c.Code, c.Fix, c.Basis, c.Example)
			continue
		}
		if bad := checkSource(t, c.Example.Bad); !slices.ContainsFunc(bad, is) {
			t.Errorf("%s: example.bad yields %v", c.Code, bad)
		}
		if good := checkSource(t, c.Example.Good); len(good) != 0 {
			t.Errorf("%s: example.good yields %v", c.Code, good)
		}
	}
}
