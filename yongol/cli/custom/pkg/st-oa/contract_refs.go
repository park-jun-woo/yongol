//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what contractRefs — 계약 하나의 prop·이벤트 스키마에 있는 $ref 스키마 전부(적힌 순서)
package stoa

import "github.com/park-jun-woo/stml"

// contractRefs lists every schema with a $ref in the props, then the
// events, of c.
func contractRefs(c *stml.Contract) []*stml.Schema {
	var out []*stml.Schema
	for _, name := range c.PropOrder {
		out = append(out, schemaRefs(c.Props[name])...)
	}
	for _, name := range c.EventOrder {
		out = append(out, schemaRefs(c.Events[name])...)
	}
	return out
}
