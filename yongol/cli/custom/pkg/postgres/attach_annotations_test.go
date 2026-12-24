//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what attachAnnotations — 실제 SQL의 주석 표시를 위치 규칙대로 테이블·열·INSERT에 붙이고, 산문 주석은 건너뛰며, 대상 없음·맞지 않음은 진단한다
package postgres

import (
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestAttachAnnotations(t *testing.T) {
	sql := "-- users table\n" + // 1: prose, ignored
		"-- @archived\n" + // 2: own line above CREATE TABLE -> table
		"CREATE TABLE users (\n" + // 3
		"  id bigint PRIMARY KEY, -- @sensitive\n" + // 4: trailing, past "," -> column id
		"  -- @rename from=mail to=email\n" + // 5: own line above -> column email
		"  email text,\n" + // 6
		"  name text -- @nullable @backfill default=x\n" + // 7: two tags on the last column
		"); -- @func-managed\n" + // 8: trailing ");" -> table
		"/* @sentinel */\n" + // 9: block comment above INSERT
		"INSERT INTO users (id) VALUES (1);\n" + // 10
		"-- @sentinel\n" + // 11: above CREATE INDEX: not an INSERT
		"CREATE INDEX users_name ON users (name);\n" + // 12
		"-- @bogus\n" + // 13: unknown tag
		"-- @nullable\n" // 14: nothing below
	f, frags := convertTestFile(t, sql)
	attachAnnotations(f, frags)

	users := frags[0].delta
	if !users.Archived || !users.FuncManaged || users.RenameFrom != "" {
		t.Errorf("table annotations: archived=%v func-managed=%v rename=%q", users.Archived, users.FuncManaged, users.RenameFrom)
	}
	want := []schema.Column{
		{Sensitive: true},
		{RenameFrom: "mail"},
		{Nullable: true, Backfill: "x"},
	}
	for i := range want {
		got := users.Columns[i]
		want[i].Name, want[i].Pos, want[i].Type, want[i].RawType, want[i].NotNull = got.Name, got.Pos, got.Type, got.RawType, got.NotNull
		if got != want[i] {
			t.Errorf("column %s: got %+v want %+v", got.Name, got, want[i])
		}
	}
	if ins := frags[1].delta.Inserts[0]; !ins.Sentinel {
		t.Errorf("INSERT not marked @sentinel")
	}
	wantDiags := []string{
		"11:4 PGP-007 @sentinel cannot annotate CREATE INDEX statement",
		"13:4 PGP-005 unknown annotation @bogus",
		"14:4 PGP-008 @nullable annotates nothing: put it at the end of the line it annotates or on the line directly above it",
	}
	if d := diagLines(f.diags); !slices.Equal(d, wantDiags) {
		t.Errorf("diags:\n%q\nwant\n%q", d, wantDiags)
	}

	empty, none := convertTestFile(t, "-- @archived\n")
	attachAnnotations(empty, none)
	if d := diagLines(empty.diags); len(d) != 1 || !strings.HasPrefix(d[0], "1:4 PGP-008 ") {
		t.Errorf("comment-only file: diags %q", d)
	}
}
