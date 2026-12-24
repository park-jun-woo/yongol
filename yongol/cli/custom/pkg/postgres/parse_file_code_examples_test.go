//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what ParseFile·ParseQueryFile — codes.yaml의 example.bad는 그 코드를 코드 글자에 맞는 수준·단계로 내고 example.good은 진단이 없다(예시가 있는 코드 전부)
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseFileCodeExamples(t *testing.T) {
	n := 0
	for _, c := range schema.CodeInfos() {
		if c.Example.Bad == "" {
			continue
		}
		n++
		bad := exampleDiags(c.Code, c.Example.Bad)
		good := exampleDiags(c.Code, c.Example.Good)
		hit := slices.ContainsFunc(bad, func(d diagnostic.Diagnostic) bool { return d.Code == c.Code && diagnostic.Equal(d, filledDiag(d)) })
		if !hit || len(good) != 0 {
			t.Errorf("%s: bad example gives %v, good example gives %v", c.Code, diagLines(bad), diagLines(good))
		}
	}
	if n == 0 {
		t.Fatal("no code has an example")
	}
}
