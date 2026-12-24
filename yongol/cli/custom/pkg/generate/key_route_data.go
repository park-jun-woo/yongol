//ff:type feature=generate type=model
//ff:what keyRouteData — API 키를 받는 op의 gin 경로(메서드와 접두사 붙은 패턴)와 키 헤더
package generate

// keyRouteData is the route of an operation that takes API keys, "GET
// /v1/orders/:id" as gin names it (method, then gin.Context.FullPath).
type keyRouteData struct {
	Route  string
	Header string
}
