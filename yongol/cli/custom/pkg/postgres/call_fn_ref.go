//ff:func feature=postgres type=parser control=selection
//ff:what callFnRef — sqlc.<함수> 이름을 매개변수 표기(arg/narg/slice) 또는 embed로, 모르는 함수는 err
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// callFnRef starts the reference of a sqlc.<fn> call.
func callFnRef(fn string) sqlcRef {
	switch fn {
	case "arg":
		return sqlcRef{style: schema.ParamArg}
	case "narg":
		return sqlcRef{style: schema.ParamNarg}
	case "slice":
		return sqlcRef{style: schema.ParamSlice}
	case "embed":
		return sqlcRef{embed: true}
	}
	return sqlcRef{err: "unknown function sqlc." + fn + ": sqlc knows sqlc.arg, sqlc.narg, sqlc.slice and sqlc.embed"}
}
