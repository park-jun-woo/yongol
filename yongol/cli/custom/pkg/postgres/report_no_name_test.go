//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what reportNoName — 이름 없는 문장을 진단하고, 바로 앞 쿼리가 있으면 그 이름을 들어 한 이름 아래 문장 여럿임을 알리는지
package postgres

import (
	"slices"
	"testing"
)

func TestReportNoName(t *testing.T) {
	cases := []struct {
		prev string
		want []string
	}{
		{"", []string{`2:1 MOP-003 statement has no "-- name: <Name> :<kind>" comment: sqlc skips it`}},
		{"GetUser", []string{`2:1 MOP-003 statement after query GetUser has no "-- name: <Name> :<kind>" comment: a name covers one statement, and sqlc skips this one`}},
	}
	for _, tc := range cases {
		qf := &queryFile{sourceFile: testFile(t, "SELECT 1;\nSELECT 2;"), embeds: map[int]bool{}, headers: map[int]bool{}}
		reportNoName(qf, 10, tc.prev)
		if d := diagLines(qf.diags); !slices.Equal(d, tc.want) {
			t.Errorf("prev %q: diags %q, want %q", tc.prev, d, tc.want)
		}
	}
}
