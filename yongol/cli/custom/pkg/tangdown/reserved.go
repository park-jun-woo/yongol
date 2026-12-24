//ff:type feature=tangdown type=model
//ff:what reserved — 프로파일 예약 이름(맥락 루트 current-claim·request·query·client·message)
package tangdown

// Reserved names of the profile (GRAMMAR.md). Context keys are lower
// kebab-case: the roots below, the field steps under them and every do
// output key.
const (
	rootClaim   = "current-claim" // login user claims (manifest backend.auth.claims keys in kebab-case; legacy currentUser)
	rootRequest = "request"       // request fields of an endpoint (OpenAPI field names in kebab-case)
	rootQuery   = "query"         // list query options of an endpoint (legacy query: pagination, sort, filter)
	rootClient  = "client"        // HTTP client of an endpoint: ip, user-agent (the yongol bridge fills it from the request)
	rootMessage = "message"       // subscribed message fields (legacy message, handler endpoints only)
)
