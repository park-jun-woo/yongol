//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what sqlScan.numberTarget — $k의 모든 자리가 묶이고 꼴이 하나로 같을 때만 그 꼴, 묶이지 않은 자리·모름·어긋남은 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSqlScanNumberTarget(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL, age integer NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Find :many
SELECT id FROM users WHERE email = @email;
`)
	q := &qs[0]
	s := &sqlScan{
		Uses: []paramUse{
			{Number: 1, Column: "id"},
			{Number: 1, Column: "age"},
			{Number: 2, Column: "id"},
			{Number: 2, Column: "email"},
			{Number: 3, Column: "email"},
			{Number: 4, Column: "nope"},
			{Number: 5, Fixed: true, Kind: targetInteger},
			{Number: 5, Column: "age"},
			{Number: 6, Column: "email"},
		},
		Refs: map[int]int{1: 2, 2: 2, 3: 1, 4: 1, 5: 2, 6: 2, 7: 1},
	}
	cases := []struct {
		k      int
		opaque bool
		want   targetKind
	}{
		{1, false, targetInteger}, // id and age both integer
		{2, false, targetUnknown}, // integer and text
		{3, false, targetString},
		{3, true, targetUnknown}, // unqualified column under an opaque scan
		{4, false, targetUnknown},
		{5, false, targetInteger},
		{6, false, targetUnknown}, // one of two occurrences is not typed
		{7, false, targetUnknown}, // no use at all
		{8, false, targetUnknown},
	}
	for _, c := range cases {
		s.Opaque = c.opaque
		if got := s.numberTarget(c.k, q, tables); got != c.want {
			t.Errorf("numberTarget(%d, opaque=%v) = %q, want %q", c.k, c.opaque, got, c.want)
		}
	}
}
