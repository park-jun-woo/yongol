//ff:func feature=hurl type=parser control=sequence
//ff:what withRecoverable — 오류의 회복 가능 여부만 바꾼 사본
package hurl

// withRecoverable returns a copy of e with its recoverable flag set to rec
// (to_recoverable / to_non_recoverable of hurl_core).
func withRecoverable(e *parseError, rec bool) *parseError {
	c := *e
	c.recoverable = rec
	return &c
}
