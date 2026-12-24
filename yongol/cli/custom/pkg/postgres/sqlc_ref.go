//ff:type feature=postgres type=model
//ff:what sqlcRef — 쿼리 파일 안 sqlc 표기 하나($N, @x, sqlc.arg/narg/slice/embed)의 바이트 구간과 이름
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// sqlcRef is one parameter or sqlc.* call found in the scan tokens of a
// query file. start..end is its byte span. ident is the text that stands
// in for an embed (`t` of sqlc.embed(t)); err is set for a malformed
// sqlc.* call, which is reported and left as written.
type sqlcRef struct {
	style      schema.ParamStyle // "" for sqlc.embed
	embed      bool
	start, end int
	name       string
	quoted     bool
	number     int
	ident      string
	err        string
}
