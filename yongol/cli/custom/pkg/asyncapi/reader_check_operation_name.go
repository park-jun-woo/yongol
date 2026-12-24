//ff:func feature=asyncapi type=rule control=sequence
//ff:what reader.checkOperationName — 오퍼레이션 이름(AAV-008): PascalCase이고, send면 생성 패키지가 스스로 드러내는 이름(Funcs, Hub, 클라이언트는 Frames와 Init도)이 아니다
package asyncapi

import (
	"fmt"
	"regexp"
	"slices"
)

var operationName = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)

// reservedSends are the names the generated package of an app
// (yongol/async) exports beside one function per send operation, and
// reservedClientSends those the package of a client has besides.
var (
	reservedSends       = []string{"Funcs", "Hub"}
	reservedClientSends = []string{"Frames", "Init"}
)

// checkOperationName checks the key of the operations entry e.
func (r *reader) checkOperationName(e entry) {
	name := e.key.Value
	if !operationName.MatchString(name) {
		r.report(CodeOperationName, e.key, fmt.Sprintf("operation %q must be PascalCase", name), "The key is the features op and the TANGDOWN flow name, such as Subscribe")
	}
	taken := slices.Contains(reservedSends, name) || r.dials && slices.Contains(reservedClientSends, name)
	if taken && text(find(e.val, "action").val) == "send" {
		r.report(CodeOperationName, e.key, fmt.Sprintf("send operation %q takes a name the generated package has for itself (Funcs, Hub; in a client also Frames, Init)", name), "Rename the operation, such as Deliver")
	}
}
