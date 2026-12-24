//ff:type feature=schema type=model
//ff:what ParamStyle — 쿼리 매개변수 표기($N, @x, sqlc.arg, sqlc.narg, sqlc.slice)
package schema

// ParamStyle is how a query parameter is written.
type ParamStyle string

// The parameter notations.
const (
	ParamPositional ParamStyle = "positional" // $1
	ParamAt         ParamStyle = "at"         // @name
	ParamArg        ParamStyle = "arg"        // sqlc.arg(name)
	ParamNarg       ParamStyle = "narg"       // sqlc.narg(name): nullable
	ParamSlice      ParamStyle = "slice"      // sqlc.slice(name): a list
)
