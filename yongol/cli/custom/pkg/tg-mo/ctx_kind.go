//ff:func feature=tgmo type=util control=selection
//ff:what ctxKind — 맥락 참조 인자의 값 꼴(예약 루트 통째, request·query는 OpenAPI, current-claim은 클레임, client는 문자열, 그 밖은 모델 결과)
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// ctxKind returns the value kind of the context reference a of call c in
// a document whose keys are written by writers: valueRoot for a whole
// reserved root; a request or query field from the OpenAPI operation c's
// endpoint is bound to; a current-claim field from its manifest claim;
// client ip and user-agent are strings; a message field is not traced;
// any other key is a do output (rowKind).
func ctxKind(a ast.DoArg, c call, writers map[string][]*schema.Query, in *input) valueKind {
	switch {
	case a.Sub == "" && reservedRoot(a.Value):
		return valueRoot
	case a.Value == "request":
		return in.Ops[c.Endpoint].Request[squash(a.Sub)]
	case a.Value == "query":
		return in.Ops[c.Endpoint].Query[squash(a.Sub)]
	case a.Value == "current-claim":
		return in.Claims[a.Sub]
	case a.Value == "client" && (a.Sub == "ip" || a.Sub == "user-agent"):
		return valueString
	case reservedRoot(a.Value):
		return valueUnknown
	default:
		return rowKind(writers[a.Value], a.Sub, in.Tables)
	}
}
