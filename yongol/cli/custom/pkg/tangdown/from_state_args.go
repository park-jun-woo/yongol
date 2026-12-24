//ff:type feature=tangdown type=model
//ff:what fromStateArgs — from 상태 꼴 호스트 규칙의 두 인자 이름(상태 리터럴, 상태 열 맥락 참조)
package tangdown

// fromStateArgs names the two rule arguments of a from-state test: the
// one holding the from-state literal and the one reading the state column
// from the context.
type fromStateArgs struct {
	State  string // argument whose value is the literal from-state
	Column string // argument whose value is 맥락["<row key>"]["<column>"]
}
