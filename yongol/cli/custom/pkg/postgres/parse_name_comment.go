//ff:func feature=postgres type=parser control=sequence
//ff:what parseNameComment — "-- name: X :kind" 줄을 sqlc metadata.ParseQueryNameAndType와 같게 읽는다
package postgres

import (
	"strconv"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// parseNameComment reads a name comment line the way sqlc's
// internal/metadata.ParseQueryNameAndType does: the marker must be
// followed by exactly " name: ", and the line must split on single spaces
// into marker, "name:", name and ":kind" (a trailing "*/" dropped). code
// and msg are set when sqlc would reject it.
func parseNameComment(line string) (name string, cmd schema.QueryCmd, code, msg string) {
	if !strings.HasPrefix(line[2:], " name: ") {
		return "", "", schema.CodeQueryName, "invalid name comment " + strconv.Quote(line) + `: sqlc needs exactly "-- name: <Name> :<kind>"`
	}
	part := strings.Split(strings.TrimSpace(line), " ")
	if strings.HasPrefix(line, "/*") {
		part = part[:len(part)-1]
	}
	if len(part) == 3 {
		return "", "", schema.CodeQueryName, "name comment " + strconv.Quote(line) + " has no query kind (:one, :many, :exec, ...)"
	}
	if len(part) != 4 {
		return "", "", schema.CodeQueryName, "invalid name comment " + strconv.Quote(line) + `: sqlc needs exactly "-- name: <Name> :<kind>" with single spaces`
	}
	cmd, ok := queryCmd(strings.TrimSpace(part[3]))
	if !ok {
		return "", "", schema.CodeQueryUnknownCmd, "unknown query kind " + strconv.Quote(part[3]) + ": sqlc knows :one, :many, :exec, :execrows, :execresult, :execlastid, :copyfrom, :batchexec, :batchmany, :batchone"
	}
	if !isQueryName(part[2]) {
		return "", "", schema.CodeQueryName, "invalid query name " + strconv.Quote(part[2]) + ": it must be a Go identifier"
	}
	return part[2], cmd, "", ""
}
