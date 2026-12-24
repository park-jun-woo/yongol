//ff:type feature=hurl type=model
//ff:what Option — [Options] 항목 하나(이름과 값; variable이면 변수 이름도)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Option is one [Options] line. Name is the option name (Hurl 6.0.0 knows
// 35 of them). Value is a string template (paths, URLs, ...), a bool, an
// integer, a duration or a placeholder. For "variable: name=value",
// Variable is the name and Value the value.
type Option struct {
	diagnostic.Pos
	Name     string
	Variable string
	Value    Value
}
