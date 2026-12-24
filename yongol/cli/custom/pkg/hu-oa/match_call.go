//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what matchCall — 요청의 경로를 가장 잘 맞는 OpenAPI 경로에 맞추고, 그 경로(같은 app)에서 메서드가 같은 operation을 고른다
package huoa

// matchCall fills c.Route with an operation of the route c.Path matches
// best and c.Op with the operation of that route and app whose method
// is the request's.
func matchCall(c call, ops []operation) call {
	c.Route = bestRoute(ops, splitPath(c.Path))
	if c.Route == nil {
		return c
	}
	for i := range ops {
		o := &ops[i]
		if o.App == c.Route.App && o.Route == c.Route.Route && o.Method == c.Entry.Request.Method {
			c.Op = o
		}
	}
	return c
}
