//ff:func feature=postgres type=test control=sequence
//ff:what reportUnusedEmbeds — 결과 열이 가져가지 않은 sqlc.embed만 진단하고, 가져간 embed와 매개변수는 두지 않는다
package postgres

import (
	"slices"
	"testing"
)

func TestReportUnusedEmbeds(t *testing.T) {
	sql := "SELECT sqlc.embed(a), sqlc.embed(b), @p FROM a, b;"
	qf, _ := testQueryFile(t, sql)
	qf.embeds[7] = true // sqlc.embed(a) was taken by a result column
	reportUnusedEmbeds(qf)
	want := []string{"1:23 MOP-007 sqlc.embed(b) is only read as an item of a SELECT or RETURNING list"}
	if got := diagLines(qf.diags); !slices.Equal(got, want) {
		t.Errorf("diags = %q, want %q", got, want)
	}
}
