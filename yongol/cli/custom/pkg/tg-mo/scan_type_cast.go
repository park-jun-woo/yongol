//ff:func feature=tgmo type=util control=sequence
//ff:what sqlScan.scanTypeCast — 매개변수를 바로 형 변환한 자리(@x::int8)는 그 형의 꼴로 묶는다
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// scanTypeCast records a parameter cast directly ($k::type): sqlc types
// it after the cast type.
func (s *sqlScan) scanTypeCast(x *pg.TypeCast) {
	k := paramNumber(x.GetArg())
	names := x.GetTypeName().GetNames()
	if k == 0 || len(names) == 0 {
		return
	}
	name := names[len(names)-1].GetString_().GetSval()
	s.Uses = append(s.Uses, paramUse{Number: k, Fixed: true, Kind: castTarget(name, len(x.GetTypeName().GetArrayBounds()) > 0)})
}
