//ff:func feature=stoa type=util control=selection
//ff:what valueType — data-in 값 하나의 형(참조·리터럴·객체·배열)
package stoa

import "github.com/park-jun-woo/stml"

// valueType is the type of one data-in value: a reference has the type of
// what it reads, a literal its JSON type, a nested object or array its
// kind (items are not typed).
func valueType(in *input, sc *scope, v stml.Value) *vtype {
	switch v.Kind {
	case stml.ValueRef:
		return refType(in, sc, v.Ref)
	case stml.ValueLiteral:
		return literalType(v.Literal)
	case stml.ValueObject:
		return &vtype{Kinds: []string{"object"}}
	case stml.ValueArray:
		return &vtype{Kinds: []string{"array"}}
	}
	return nil
}
