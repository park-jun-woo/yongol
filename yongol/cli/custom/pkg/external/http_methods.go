//ff:type feature=external type=model
//ff:what httpMethods — 경로 하나 안에서 operation을 내는 메서드 순서
package external

// httpMethods is the order of the operations of one path in the registry.
var httpMethods = []string{"GET", "PUT", "POST", "DELETE", "OPTIONS", "HEAD", "PATCH", "TRACE"}
