//ff:type feature=openapi type=model
//ff:what walkKey — 이미 돈 포인터를 알아보는 열쇠(주소와 타입)
package openapi

import "reflect"

// walkKey identifies a visited pointer. The type is part of the key
// because a struct and its first field share an address.
type walkKey struct {
	addr uintptr
	typ  reflect.Type
}
