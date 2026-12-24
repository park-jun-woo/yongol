//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what constraintOptions — 제약이 쓴 미지원 절만 set으로 표시하고, MATCH SIMPLE은 미지원으로 치지 않는다
package postgres

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestConstraintOptions(t *testing.T) {
	all := []string{"DEFERRABLE", "INITIALLY DEFERRED", "NOT VALID", "NO INHERIT", "NULLS NOT DISTINCT", "INCLUDE",
		"WITH (index parameters)", "USING INDEX", "USING INDEX TABLESPACE", "ON DELETE SET NULL/DEFAULT (columns)", "MATCH FULL/PARTIAL"}
	every := &pg.Constraint{Deferrable: true, Initdeferred: true, SkipValidation: true, IsNoInherit: true, NullsNotDistinct: true,
		Including: []*pg.Node{pg.MakeStrNode("b")}, Options: []*pg.Node{pg.MakeStrNode("o")}, Indexname: "ix", Indexspace: "ts",
		FkDelSetCols: []*pg.Node{pg.MakeStrNode("a")}, FkMatchtype: "f"}
	cases := []struct {
		name string
		c    *pg.Constraint
		want []string
	}{
		{"nothing set", &pg.Constraint{}, nil},
		{"MATCH SIMPLE", &pg.Constraint{FkMatchtype: "s"}, nil},
		{"MATCH PARTIAL", &pg.Constraint{FkMatchtype: "p"}, []string{"MATCH FULL/PARTIAL"}},
		{"everything set", every, all},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			names, set := testOptionNames(constraintOptions(tc.c))
			if !slices.Equal(names, all) || !slices.Equal(set, tc.want) {
				t.Errorf("names=%v set=%v want %v", names, set, tc.want)
			}
		})
	}
}
