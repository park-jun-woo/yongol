//ff:func feature=asyncapi type=rule control=sequence
//ff:what frameDiagnostic — 두 receive 메시지를 가를 수 없다는 AAV-011(뒤 오퍼레이션의 메시지 자리에)
package asyncapi

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func frameDiagnostic(first, second *Operation) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Pos: second.MessagesPos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeFrame,
		Message: fmt.Sprintf("a frame cannot be told apart between message %q (%s) and message %q (%s)", first.Message().Key, first.Key, second.Message().Key, second.Key),
		Advice:  "Give both payloads a required property with a different const in each, such as type: {const: subscribe} and type: {const: publish}",
	}
}
