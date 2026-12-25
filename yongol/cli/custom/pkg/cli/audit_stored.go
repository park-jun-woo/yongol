//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditStored — 쿼리가 주어진 매개변수를 그대로(또는 열과 같은 형으로의 형 변환만 거쳐) 저장하는 DDL 열들
package cli

import (
	pg "github.com/pganalyze/pg_query_go/v6"
)

// auditStored returns the DDL columns q stores one of params in: the
// parameter itself, or the parameter cast to the type of the column
// (auditCastFits). A query that cannot be parsed gives nil.
func auditStored(q auditQuery, params map[string]bool) []auditInput {
	sql, names, ok := auditNumberedSQL(q.Query)
	if !ok || len(params) == 0 {
		return nil
	}
	tree, err := pg.Parse(sql)
	if err != nil || len(tree.GetStmts()) != 1 {
		return nil
	}
	var out []auditInput
	for _, w := range auditWrites(tree.GetStmts()[0].GetStmt()) {
		value, cast := w.Value, w.Value.GetTypeCast()
		if cast != nil {
			value = cast.GetArg()
		}
		k := int(value.GetParamRef().GetNumber())
		if k < 1 || k > len(names) || !params[names[k-1]] {
			continue
		}
		t := auditTargetTable(q.Tables, w.Table)
		if t == nil {
			continue
		}
		c := t.Column(w.Column)
		if c == nil || (cast != nil && !auditCastFits(cast.GetTypeName(), c)) {
			continue
		}
		out = append(out, auditInput{Database: q.Database, Schema: t.Schema, Table: t.Name, Column: c.Name})
	}
	return out
}
