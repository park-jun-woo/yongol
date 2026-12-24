//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.endpointCalls — 업무 하나의 do마다 부르는 함수(별칭이 없으면 같은 패키지의 업무)를 endpointCall로 만든다
package tangdown

import (
	"path/filepath"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// endpointCalls lists the do statements of the endpoint ep of d. A call
// without an alias is to an endpoint of the same package; the path of an
// alias is relative to the directory of d.
func (d *Document) endpointCalls(ep ast.Endpoint) []endpointCall {
	var out []endpointCall
	for _, e := range ep.Execs {
		if e.Func == nil {
			continue
		}
		p, _ := d.seePath(e.Func.Alias)
		mfa := ""
		if p == PathMFA {
			mfa = e.Func.Name
		}
		out = append(out, endpointCall{
			Name:   ep.Name,
			Caller: caseKey(d.packageKey(), ep.Name),
			Callee: caseKey(filepath.Join(d.packageKey(), filepath.FromSlash(p)), e.Func.Name),
			Serve:  p == PathServe && e.Func.Name == "Run",
			Frames: p == PathAsync && e.Func.Name == "Frames",
			MFA:    mfa,
		})
	}
	return out
}
