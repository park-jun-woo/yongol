//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what Check — 서비스 경계 검사와 TANGDOWN 기본 진단을 모은다
package tangdown

import (
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs TANGDOWN once per package and checks the app boundary.
func Check(s *Set) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	ctx := tangine.NewContext()
	documents := make([]func() error, len(s.Docs))
	for i, d := range s.Docs {
		documents[i] = func() error { out = append(out, CheckDocument(d)...); return nil }
	}
	ctx.Set("documents", documents)
	ctx.Set("actions", map[string]any{
		"packageDiags": func() error { out = append(out, s.packageDiags()...); return nil },
		"sort":         func() error { diagnostic.Sort(out); return nil },
	})
	if err := check.InspectServices(ctx, nil); err != nil {
		panic(err)
	}
	return out
}
