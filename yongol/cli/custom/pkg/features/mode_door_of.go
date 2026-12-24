//ff:func feature=features type=util control=selection
//ff:what Mode.doorOf — path 하나가 어느 문의 것인지(문을 가르는 유일한 곳). 복합에서는 "대문자 낱말 + 공백 + /"이면 http, 그 밖은 cli
package features

import "regexp"

// reRoutePath is the form of an HTTP path: an upper-case word, a space and
// a route. Any such word counts, so that FTV-004 can say why an unknown
// method or a stray space is wrong instead of taking it for a command.
var reRoutePath = regexp.MustCompile(`^[A-Z]+ +/`)

// reReceivePath tells a WebSocket message: RECEIVE, then the address of the
// channel. RECEIVE is no HTTP method, so no route has this form.
var reReceivePath = regexp.MustCompile(`^RECEIVE +/`)

// doorOf returns the door path belongs to. It is the one place that tells
// the doors apart; only a mixed catalog looks at the form of the path.
func (m Mode) doorOf(path string) Door {
	switch {
	case m == ModeCLI:
		return DoorCLI
	case m == ModeMixed && reReceivePath.MatchString(path):
		return DoorWS
	case m == ModeMixed && !reRoutePath.MatchString(path):
		return DoorCLI
	default:
		return DoorHTTP
	}
}
