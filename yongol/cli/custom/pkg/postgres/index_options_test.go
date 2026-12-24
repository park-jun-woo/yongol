//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what indexOptions — CREATE INDEX가 쓴 미지원 절(INCLUDE, WITH, TABLESPACE, NULLS NOT DISTINCT)만 set으로 표시한다
package postgres

import (
	"slices"
	"testing"
)

func TestIndexOptions(t *testing.T) {
	all := []string{"INCLUDE", "WITH (index parameters)", "TABLESPACE", "NULLS NOT DISTINCT"}
	cases := []struct {
		name, sql string
		want      []string
	}{
		{"none", "CREATE UNIQUE INDEX ix ON t (a) WHERE a > 0", nil},
		{"all", "CREATE UNIQUE INDEX ix ON t (a) INCLUDE (b) NULLS NOT DISTINCT WITH (fillfactor = 70) TABLESPACE ts", all},
		{"with only", "CREATE INDEX ON t (a) WITH (fillfactor = 70)", []string{"WITH (index parameters)"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, raw := testStmt(t, tc.sql)
			names, set := testOptionNames(indexOptions(raw.Stmt.GetIndexStmt()))
			if !slices.Equal(names, all) || !slices.Equal(set, tc.want) {
				t.Errorf("names=%v set=%v want %v", names, set, tc.want)
			}
		})
	}
}
