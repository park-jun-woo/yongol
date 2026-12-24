//ff:type feature=tgmo type=model
//ff:what input — 규칙이 읽는 것(파싱된 TANGDOWN 문서마다 do 호출·맥락 경로, 쿼리마다 그 DB의 DDL 테이블, operation별 request·query 필드 꼴, current-claim 키별 꼴, 자원 테이블별 상태 열)
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// input is what the rules read: every parsed TANGDOWN document in path
// order, with its do calls (each bound to its model query when it calls
// yongol/model) and its context paths. TGMOV-010 also reads the DDL
// tables of each query's database (Tables), the request and query field
// kinds of every operation by operationId (Ops) and the current-claim
// field kinds (Claims); each is empty when its SSOT was not given.
// TGMOV-011 reads the state column (kebab-case) each resource table's
// transitions test (StateColumns, by table key); TGMOL-001 reads it too.
// TGMOV-012 reads the queries by name (Queries) and the do statements that
// call yongol/mfa (MFA).
type input struct {
	Docs         []document
	Tables       map[*schema.Query][]schema.Table
	Ops          map[string]opKinds
	Claims       map[string]valueKind
	StateColumns map[string]string
	Transitions  map[string]bool
	Queries      map[string]*schema.Query
	MFA          []tangdown.OpExec
}
