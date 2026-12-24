//ff:func feature=tangdown type=rule control=selection
//ff:what Document.handlerExecDiags — 처리기 문서의 do 하나: 응답 do·응답 출력이면 YGV-037, 큐 발행이면 YGV-039
package tangdown

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// handlerExecDiags checks one do statement e of a handler document d:
// nobody reads a handler's answer, and a handler has no publish list.
func (d *Document) handlerExecDiags(e ast.Exec) []diagnostic.Diagnostic {
	at := stmtSpan(e.Line, e.Col, e.EndLine, e.EndCol)
	switch {
	case judge(policy.CheckingYGV037, map[string]any{
		"response": d.isHost(e, pathResponse, ""),
		"output":   writesResponse(e),
	}):
		return []diagnostic.Diagnostic{d.crossDiag(CodeHandlerResponse, at, fmt.Sprintf("handler writes a response (%s); nobody reads a handler's answer", execOwner(e)), "Remove the response do; return an error to report a failure")}
	case judge(policy.CheckingYGV039, map[string]any{"handlerPublish": d.isHost(e, pathQueue, "Publish")}):
		return []diagnostic.Diagnostic{d.crossDiag(CodePublishSpec, at, "handler publishes to the queue, but a features topic has no publish list", "Publish from an op (features op publish), not from a handler")}
	}
	return nil
}
