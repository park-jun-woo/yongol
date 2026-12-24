//ff:type feature=tangdown type=model
//ff:what reject — 거절 do의 참조 경로(tangstd/errors)·함수·인자 이름과 관문 상태 코드
package tangdown

// A rejection is the do `error`.`Response` of tangstd's errors package
// with the named arguments code (HTTP status, a number) and message: it
// returns *errors.ServiceError{Status, Message} and stops the endpoint.
// A gate on a transition accepts 400 or gateConflict.
const (
	pathErrors   = "tangstd/errors"
	rejectFunc   = "Response"
	rejectCode   = "code"
	rejectMsg    = "message"
	gateConflict = "409"
)
