//ff:type feature=tangdown type=model
//ff:what fromStateForms — 전이 사안의 from 상태 규칙으로 받는 호스트 함수(state IsCurrentState, expression Equals)와 그 인자 이름
package tangdown

// Logical See paths of the tangstd rule packages a transition's
// from-state rule may call.
const (
	pathState      = "tangstd/state"
	pathExpression = "tangstd/expression"
)

// fromStateForms maps "<See path>.<function>" of every host rule that
// can test a transition's from-state to its argument names: tangine
// state.IsCurrentState {from: "A", current-state: 맥락[row][col]} and
// expression.Equals {value: 맥락[row][col], target: "A"}.
var fromStateForms = map[string]fromStateArgs{
	pathState + ".IsCurrentState": {State: "from", Column: "current-state"},
	pathExpression + ".Equals":    {State: "target", Column: "value"},
}
