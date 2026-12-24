//ff:type feature=tangdown type=model
//ff:what hostContextKeys — yongol 처리기가 업무 전에 맥락에 넣는 키(예약 루트 current-claim·request·query·client·message)
package tangdown

// hostContextKeys are the context keys the generated bridge puts in before
// an endpoint body runs: the reserved roots of YGV-029 (which of them an op
// or a handler endpoint reads is YGV-036's). tangdown's package check takes
// them as there from the first step (TGV-041). Row keys are not among them:
// an op document writes them with a do output before the cases that read
// them, which is what TGV-041 checks.
var hostContextKeys = []string{rootClaim, rootRequest, rootQuery, rootClient, rootMessage}
