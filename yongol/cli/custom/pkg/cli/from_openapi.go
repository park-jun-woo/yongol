//ff:func feature=cli type=util control=iteration dimension=1
//ff:what fromOpenAPI — openapi.Diagnostic을 공용 diagnostic.Diagnostic으로 옮긴다(단계는 코드 글자에서)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// fromOpenAPI converts the openapi package's own diagnostics.
func fromOpenAPI(diags []openapi.Diagnostic) []diagnostic.Diagnostic {
	out := make([]diagnostic.Diagnostic, 0, len(diags))
	for _, d := range diags {
		out = append(out, diagnostic.Diagnostic{
			Pos:   diagnostic.Pos{File: d.File, Line: d.Line, Col: d.Col},
			Phase: phaseOf(d.Code), Level: diagnostic.Level(d.Level), Code: d.Code, Message: d.Message,
		})
	}
	return out
}
