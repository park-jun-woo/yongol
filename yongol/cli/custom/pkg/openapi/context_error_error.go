//ff:func feature=openapi type=util control=sequence
//ff:what contextError.Error — 바깥 문맥이 붙은 항목 문구
package openapi

// Error returns the item's text inside the wrapper's context.
func (e *contextError) Error() string { return e.msg }
