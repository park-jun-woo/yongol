//ff:type feature=asyncapi type=model
//ff:what literalCheck — do 문장 하나가 글자로 적은 값을 메시지 스키마와 대조하는 동안의 상태(진단을 모은다)
package asyncapi

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// literalCheck walks the arguments of exec beside the payload schema of
// message, whose $refs point into definitions.
type literalCheck struct {
	message     *Message
	exec        tangdown.OpExec
	definitions map[string]any
	code, op    string
	out         []diagnostic.Diagnostic
}
