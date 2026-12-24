//ff:func feature=postgres type=test control=sequence
//ff:what readNameHeader — 문장 영역의 주석 가운데 name 주석만 읽어 첫 것을 쓰고, 두 번째는 진단하며, 영역 밖 주석은 두는지
package postgres

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestReadNameHeader(t *testing.T) {
	sql := "SELECT 1;\n" + // 1: tokens 0-2
		"-- desc\n" + // 2: token 3, a comment but not a name comment
		"-- name: B :one\n" + // 3: token 4, the name
		"/* name: C :one */\n" + // 4: token 5, second name comment
		"SELECT 2;\n" + // 5: tokens 6-8
		"-- name: D :one\n" // 6: token 9, after the statement
	qf := &queryFile{sourceFile: testFile(t, sql), embeds: map[int]bool{}, headers: map[int]bool{}}
	regionStart := strings.Index(sql, ";") + 1
	end := strings.Index(sql, "SELECT 2") + len("SELECT 2")

	h := readNameHeader(qf, regionStart, end)
	want := nameHeader{seen: true, found: true, ok: true, name: "B", cmd: schema.CmdOne, offset: strings.Index(sql, "-- name: B")}
	if h != want {
		t.Errorf("header = %+v, want %+v", h, want)
	}
	if !maps.Equal(qf.headers, map[int]bool{4: true, 5: true}) {
		t.Errorf("headers = %v, want map[4:true 5:true]", qf.headers)
	}
	wantDiags := []string{"4:1 MOP-004 second name comment for one statement: sqlc reads only the first one; give each query its own statement"}
	if d := diagLines(qf.diags); !slices.Equal(d, wantDiags) {
		t.Errorf("diags:\n%q\nwant\n%q", d, wantDiags)
	}

	if h := readNameHeader(qf, 0, len("SELECT 1")); h != (nameHeader{}) {
		t.Errorf("statement without name comment: header = %+v", h)
	}
}
