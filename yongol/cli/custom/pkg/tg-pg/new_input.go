//ff:func feature=tgpg type=util control=iteration dimension=1
//ff:what newInput — 파싱된 자원 문서의 주제·전이·경로 참조와 DB 이름 순 DDL 테이블을 규칙 입력에 펼친다
package tgpg

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// newInput keeps the resource documents of s that parsed, and indexes the
// tables of every database by table name in database name order. Flow
// documents are not read: their rows are what a model query returns.
func newInput(s *tangdown.Set, tables map[string][]schema.Table) *input {
	in := &input{Subjects: resourceSubjects(s), Transitions: s.Transitions(), Tables: map[string][]schema.Table{}}
	for _, r := range s.References() {
		if r.Kind == tangdown.KindResource {
			in.Refs = append(in.Refs, r)
		}
	}
	dbs := make([]string, 0, len(tables))
	for db := range tables {
		dbs = append(dbs, db)
	}
	slices.Sort(dbs)
	for _, db := range dbs {
		for _, t := range tables[db] {
			in.Tables[t.Name] = append(in.Tables[t.Name], t)
		}
	}
	return in
}
