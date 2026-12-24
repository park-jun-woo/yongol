//ff:func feature=asyncapi type=util control=sequence
//ff:what crossIssue — 교차 검사 진단 하나(검증 단계, check 수준)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

func crossIssue(pos diagnostic.Pos, code, op, msg, advice string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: code, OperationID: op, Message: msg, Advice: advice}
}
