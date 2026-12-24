//ff:type feature=tangdown type=model
//ff:what handlerClosedRoots — 구독 처리기가 읽지 못하는 맥락 루트(request·query·current-claim·client)
package tangdown

// handlerClosedRoots are the roots an HTTP request fills; a handler runs
// for a queue message without one (YGV-036).
var handlerClosedRoots = []string{rootRequest, rootQuery, rootClaim, rootClient}
