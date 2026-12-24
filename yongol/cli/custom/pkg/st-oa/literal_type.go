//ff:func feature=stoa type=util control=selection
//ff:what literalType — JSON 리터럴의 형("…" string, true·false boolean, null, 소수점·지수 있으면 number, 그 밖 integer)
package stoa

import "strings"

// literalType is the type of a JSON literal as written in data-in.
func literalType(lit string) *vtype {
	switch {
	case strings.HasPrefix(lit, `"`):
		return &vtype{Kinds: []string{"string"}}
	case lit == "true" || lit == "false":
		return &vtype{Kinds: []string{"boolean"}}
	case lit == "null":
		return &vtype{Null: true}
	case strings.ContainsAny(lit, ".eE"):
		return &vtype{Kinds: []string{"number"}}
	}
	return &vtype{Kinds: []string{"integer"}}
}
