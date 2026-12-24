//ff:func feature=cli type=util control=iteration dimension=1
//ff:what fromSchema — schema.Diagnostic(DDL·쿼리)을 공용 diagnostic.Diagnostic으로 옮긴다(수준·단계는 코드 글자에서)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// fromSchema converts the schema package's diagnostics, which carry no
// level: the kind letter of the code gives it (CodeLevel).
func fromSchema(diags []schema.Diagnostic) []diagnostic.Diagnostic {
	out := make([]diagnostic.Diagnostic, 0, len(diags))
	for _, d := range diags {
		level, _ := diagnostic.CodeLevel(d.Code)
		out = append(out, diagnostic.Diagnostic{
			Pos:   diagnostic.Pos{File: d.File, Line: d.Line, Col: d.Col},
			Phase: phaseOf(d.Code), Level: level, Code: d.Code, Message: d.Message,
		})
	}
	return out
}
