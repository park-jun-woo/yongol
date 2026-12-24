//ff:func feature=postgres type=test control=sequence
//ff:what reportOrphanNames — 어느 문장도 읽지 않은 name 주석만 진단하고 읽힌 것·설명 주석·코드 토큰은 건너뛰는지
package postgres

import (
	"slices"
	"testing"
)

func TestReportOrphanNames(t *testing.T) {
	sql := "-- name: A :one\n" + // 1: token 0, read by the statement
		"SELECT 1;\n" + // 2: tokens 1-3
		"-- desc: x\n" + // 3: token 4, prose
		"/* name: B :one */\n" // 4: token 5, orphan
	qf := &queryFile{sourceFile: testFile(t, sql), embeds: map[int]bool{}, headers: map[int]bool{0: true}}
	reportOrphanNames(qf)
	want := []string{`4:1 MOP-004 name comment "/* name: B :one */" is followed by no statement`}
	if d := diagLines(qf.diags); !slices.Equal(d, want) {
		t.Errorf("diags:\n%q\nwant\n%q", d, want)
	}
}
