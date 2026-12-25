//ff:func feature=oatg type=util control=selection
//ff:what valueReadsQuery — STML data-in 값이 ctx["query"][name]을 읽는지(객체·배열은 재귀, 리터럴은 아니다)
package oatg

import (
	"slices"

	"github.com/park-jun-woo/stml"
)

// valueReadsQuery reports whether v reads ctx["query"][name], itself or in
// a nested object or array. The name is compared as written.
func valueReadsQuery(v stml.Value, name string) bool {
	switch v.Kind {
	case stml.ValueRef:
		return v.Ref != nil && slices.Equal(v.Ref.Path, []string{stml.KeyQuery, name})
	case stml.ValueObject:
		return slices.ContainsFunc(v.Object, func(e stml.Entry) bool { return valueReadsQuery(e.Value, name) })
	case stml.ValueArray:
		return slices.ContainsFunc(v.Array, func(e stml.Value) bool { return valueReadsQuery(e, name) })
	default:
		return false
	}
}
