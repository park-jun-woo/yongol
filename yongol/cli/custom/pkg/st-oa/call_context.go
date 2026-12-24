//ff:func feature=stoa type=util control=sequence
//ff:what callContext — 호출의 속성과 연산 관측값
package stoa

import "github.com/tangine/tangine/go/pkg/tangine"

func callContext(u use, o operation, found bool) tangine.Context {
	ctx := tangine.NewContext()
	ctx.Set("attribute", u.Attr)
	ctx.Set("method", o.Method)
	ctx.Set("operationFound", found)
	return ctx
}
