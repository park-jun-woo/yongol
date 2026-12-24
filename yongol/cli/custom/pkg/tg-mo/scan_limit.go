//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what sqlScan.scanLimit — LIMIT·OFFSET 매개변수는 정수(sqlc int32)로 묶는다
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// scanLimit records LIMIT $k and OFFSET $k: sqlc types them int32.
func (s *sqlScan) scanLimit(x *pg.SelectStmt) {
	for _, n := range []*pg.Node{x.GetLimitCount(), x.GetLimitOffset()} {
		if k := paramNumber(n); k > 0 {
			s.Uses = append(s.Uses, paramUse{Number: k, Fixed: true, Kind: targetInteger})
		}
	}
}
