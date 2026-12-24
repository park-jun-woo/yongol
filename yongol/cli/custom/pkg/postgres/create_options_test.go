//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what createOptions — CREATE TABLE의 미지원 절(INHERITS, PARTITION, OF, WITH, ON COMMIT, TABLESPACE, USING, TEMP/UNLOGGED)을 쓰인 것만 set으로
package postgres

import (
	"slices"
	"testing"
)

func TestCreateOptions(t *testing.T) {
	setNames := func(opts []option) []string {
		var out []string
		for _, o := range opts {
			if o.set {
				out = append(out, o.name)
			}
		}
		return out
	}
	cases := []struct {
		sql  string
		want []string
	}{
		{"CREATE TABLE t (a int)", nil},
		{"CREATE TABLE c (b int) INHERITS (p)", []string{"INHERITS"}},
		// The grammar records the parent of PARTITION OF in inhRelations too.
		{"CREATE TABLE c PARTITION OF p FOR VALUES IN (1)", []string{"PARTITION OF"}},
		{"CREATE TABLE t (a int) PARTITION BY RANGE (a)", []string{"PARTITION BY"}},
		{"CREATE TABLE t OF mytype", []string{"OF type"}},
		{"CREATE TABLE t (a int) WITH (fillfactor = 70)", []string{"WITH (storage parameters)"}},
		{"CREATE TEMP TABLE t (a int) ON COMMIT DROP", []string{"ON COMMIT", "TEMPORARY/UNLOGGED"}},
		{"CREATE TABLE t (a int) TABLESPACE ts", []string{"TABLESPACE"}},
		{"CREATE TABLE t (a int) USING heap", []string{"USING (table access method)"}},
		{"CREATE UNLOGGED TABLE t (a int)", []string{"TEMPORARY/UNLOGGED"}},
	}
	for _, c := range cases {
		_, raw := testStmt(t, c.sql)
		if got := setNames(createOptions(raw.Stmt.GetCreateStmt())); !slices.Equal(got, c.want) {
			t.Errorf("%s: set options = %q, want %q", c.sql, got, c.want)
		}
	}
}
