//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what parseNameComment — sqlc와 같게 "-- name: X :kind" 꼴만 받고, 표시 뒤 꼴·결과 종류 없음·낱말 수·모르는 종류·이름 꼴을 진단하는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestParseNameComment(t *testing.T) {
	const exact = `: sqlc needs exactly "-- name: <Name> :<kind>"`
	cases := []struct {
		line     string
		wantName string
		wantCmd  schema.QueryCmd
		wantCode string
		wantMsg  string
	}{
		{"-- name: GetUser :one", "GetUser", schema.CmdOne, "", ""},
		{"-- name: ListUsers :many ", "ListUsers", schema.CmdMany, "", ""},
		{"/* name: Touch :exec */", "Touch", schema.CmdExec, "", ""},
		{"--name: A :one", "", "", schema.CodeQueryName, `invalid name comment "--name: A :one"` + exact},
		{"-- name: A", "", "", schema.CodeQueryName, `name comment "-- name: A" has no query kind (:one, :many, :exec, ...)`},
		{"/* name: A */", "", "", schema.CodeQueryName, `name comment "/* name: A */" has no query kind (:one, :many, :exec, ...)`},
		{"-- name: A :one extra", "", "", schema.CodeQueryName, `invalid name comment "-- name: A :one extra"` + exact + " with single spaces"},
		{"-- name:  A :one", "", "", schema.CodeQueryName, `invalid name comment "-- name:  A :one"` + exact + " with single spaces"},
		{"-- name: A :all", "", "", schema.CodeQueryUnknownCmd, `unknown query kind ":all": sqlc knows :one, :many, :exec, :execrows, :execresult, :execlastid, :copyfrom, :batchexec, :batchmany, :batchone`},
		{"-- name: 1A :one", "", "", schema.CodeQueryName, `invalid query name "1A": it must be a Go identifier`},
	}
	for _, tc := range cases {
		name, cmd, code, msg := parseNameComment(tc.line)
		if name != tc.wantName || cmd != tc.wantCmd || code != tc.wantCode || msg != tc.wantMsg {
			t.Errorf("parseNameComment(%q) = (%q, %q, %q, %q), want (%q, %q, %q, %q)", tc.line, name, cmd, code, msg, tc.wantName, tc.wantCmd, tc.wantCode, tc.wantMsg)
		}
	}
}
