//ff:type feature=openapi type=model
//ff:what contextError — 다중 오류를 감싼 오류를 펼칠 때 항목 하나에 바깥 문맥 문구를 붙인 오류
package openapi

// contextError is one item of a multi-error that was wrapped: msg is the
// wrapper's text with the whole multi-error replaced by this item's text,
// so the context ("invalid paths: ...") is not lost when the items become
// separate diagnostics. err is the item, kept in the chain for its origin.
type contextError struct {
	msg string
	err error
}
