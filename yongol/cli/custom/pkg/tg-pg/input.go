//ff:type feature=tgpg type=model
//ff:what input — 규칙이 읽는 두 SSOT를 펼친 것(자원 문서 주제·전이·경로 참조, 이름별 DDL 테이블)
package tgpg

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// input is what the rules read: the subjects, transitions and context
// paths of the parsed resource documents, and the DDL tables of every
// database by table name (one name may be created by several databases).
type input struct {
	Subjects    []subject
	Transitions []tangdown.Transition
	Refs        []tangdown.Reference
	Tables      map[string][]schema.Table
}
