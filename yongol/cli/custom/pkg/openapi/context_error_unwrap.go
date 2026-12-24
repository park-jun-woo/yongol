//ff:func feature=openapi type=util control=sequence
//ff:what contextError.Unwrap — 감싼 항목 오류(위치·가장 안쪽 오류를 찾는 사슬)
package openapi

// Unwrap returns the item, so errors.Unwrap chains reach its origin and
// its innermost error.
func (e *contextError) Unwrap() error { return e.err }
