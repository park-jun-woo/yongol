//ff:func feature=tangdown type=util control=iteration dimension=3
//ff:what Set.OpExecs — 이름이 op인 업무가 닿는 do 문장 전부(부른 다른 업무의 문장 포함, 업무마다 한 번)
package tangdown

import (
	"path/filepath"
	"slices"
)

// OpExecs returns the do statements the endpoints named op reach: their
// own, and those of every endpoint of services/ they call, each endpoint
// once. A cross check that asks what an operation answers reads these.
func (s *Set) OpExecs(op string) []OpExec {
	var out []OpExec
	seen := map[string]bool{}
	queue := []string{}
	for _, d := range s.Docs {
		if d.AST != nil && d.Kind == KindFlow {
			queue = append(queue, caseKey(d.packageKey(), op))
		}
	}
	for ; len(queue) > 0; queue = queue[1:] {
		if seen[queue[0]] {
			continue
		}
		seen[queue[0]] = true
		for _, e := range s.endpointExecs(queue[0]) {
			out = append(out, e)
			queue = append(queue, caseKey(filepath.Join(e.Doc.packageKey(), filepath.FromSlash(e.Package)), e.Exec.Func.Name))
		}
	}
	return slices.Clip(out)
}
