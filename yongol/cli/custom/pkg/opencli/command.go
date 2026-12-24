//ff:type feature=opencli type=model
//ff:what Command — Cobra 명령과 TANGDOWN 업무의 연결
package opencli

import "github.com/bcdxn/opencli/spec"

type Command struct {
	spec.CommandItem
	OperationID string // empty on groups
}
