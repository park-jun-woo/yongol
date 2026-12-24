//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what judgment.emit — 규칙 하나의 발견을 진단으로 바꿔 더한다(두 경로 공통 형식)
package manifest

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// emit adds one diagnostic per finding of rule r. Both judgment paths use
// it, so simple and graph rules report in the same form.
func (j *judgment) emit(r rule, found []Finding, basis []string) {
	for _, fd := range found {
		j.diags = append(j.diags, diagnostic.Diagnostic{
			Pos:     j.src.At(fd.Path),
			Phase:   diagnostic.PhaseValidate,
			Code:    string(r.ID),
			Level:   r.level(),
			Message: fd.Message,
			Basis:   basis,
		})
	}
}
