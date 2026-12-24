//ff:type feature=tangdown type=model
//ff:what endpointCall — 업무 본문의 do 하나가 부르는 것(부른 업무, 불린 업무 열쇠, yongol/serve의 Run인지, yongol/mfa의 어느 함수인지, yongol/async의 Frames인지)
package tangdown

// endpointCall is one do statement of an endpoint: the endpoint Name and
// its key Caller, the key Callee the called name would have as an endpoint
// of services/ (caseKey), and whether it calls yongol/serve.Run or yongol/async.Frames. MFA is the name of the
// yongol/mfa function it calls, "" when it calls none.
type endpointCall struct {
	Name   string
	Caller string
	Callee string
	Serve  bool
	Frames bool
	MFA    string
}
