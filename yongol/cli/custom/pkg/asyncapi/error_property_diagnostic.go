//ff:func feature=asyncapi type=rule control=sequence
//ff:what errorPropertyDiagnostic — 생성 코드가 채울 수 없는 거절 메시지 속성의 AAV-012
package asyncapi

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func errorPropertyDiagnostic(m *Message, p *Property) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Pos: p.Pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeErrorMessage,
		Message: fmt.Sprintf("generated code cannot fill property %q of the refusal message %q", p.Name, m.Key),
		Advice:  "Keep only const properties, status (type: integer), code and message (type: string) without further constraints, and the correlationId property, which must not be required",
	}
}
