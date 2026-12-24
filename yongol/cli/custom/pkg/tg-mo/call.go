//ff:type feature=tgmo type=model
//ff:what call — do·undo 문장 하나와 그 업무 이름(내부 본문은 빈 값), yongol/model 호출 여부, 부른 모델 쿼리(모르면 nil), 그 본문과 자리, 결과를 뒤의 거절이 판정하는가
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// call is one do or undo statement of a document. Model is set when its
// function is on a yongol/model alias; Query is then the model query of
// that name, or nil when no database has one. Body is the endpoint or
// internal body holding the statement and At its index there. Judged is
// set when a later rejection of Body is conditioned on a case that reads
// the key the do writes its result to (judgedAfter). Endpoint names the
// tangdown:업무 endpoint holding the statement (its OpenAPI operationId);
// "" for an internal trigger body.
type call struct {
	Exec     ast.Exec
	Endpoint string
	Model    bool
	Query    *schema.Query
	Body     []ast.Exec
	At       int
	Judged   bool
}
