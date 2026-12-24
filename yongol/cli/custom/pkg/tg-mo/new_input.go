//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what newInput — 파싱된 TANGDOWN 문서마다 do 호출(모델 쿼리·업무 이름에 묶고 결과 판정 여부를 적음)과 맥락 경로, 쿼리별 DDL 테이블, operation별·클레임별 값 꼴, 문서가 판정하는 자원 전이와 테이블별 상태 열을 규칙 입력에 펼친다
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// newInput keeps the documents of s that parsed, in path order, with
// their do calls bound to the model queries of every database (and marked
// when a later rejection judges their result) and the context paths each
// reads, and the resource transitions it judges with the state column of
// each table (TGMOV-011) and the tables whose transitions it judges
// (TGMOL-001); and, for TGMOV-010, the DDL tables of each query's database,
// the field kinds of every operation of apis and of every manifest claim.
func newInput(s *tangdown.Set, queries map[string][]schema.Query, tables map[string][]schema.Table, apis map[string]*openapi.Document, claims map[string]manifest.Claim) *input {
	byName := queryIndex(queries)
	cs := newCaseScope(s)
	in := &input{Tables: queryTables(queries, tables), Ops: apiKinds(apis), Claims: claimKinds(claims), StateColumns: stateColumns(s.Transitions())}
	checks := s.Checks()
	keys := transitionKeys(s.Transitions())
	in.Transitions = keys
	in.Queries, in.MFA = byName, s.PackageExecs(tangdown.PathMFA)
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		calls := docCalls(d.AST, byName)
		markJudged(cs, d, calls)
		refs := (&tangdown.Set{Docs: []*tangdown.Document{d}}).References()
		in.Docs = append(in.Docs, document{Path: d.Path, Calls: calls, Refs: refs, Moves: docMoves(checks, d.Path), Judged: judgedTables(cs, d, keys)})
	}
	return in
}
