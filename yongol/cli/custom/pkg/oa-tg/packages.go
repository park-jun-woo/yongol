//ff:type feature=oatg type=model
//ff:what 패키지·루트·자리 이름 — 응답·거절 do의 tangstd 패키지 참조 경로(tangstd/<pkg>), 생성 다리가 채우는 맥락 루트, do 인자 읽기 자리
package oatg

// The logical See paths of the tangstd packages whose dos answer and
// reject a request, the context roots the generated bridge fills from
// the decoded request, and the tangdown.Reference site of a do argument.
const (
	responsePackage = "tangstd/response"
	errorsPackage   = "tangstd/errors"
	rootRequest     = "request"
	rootQuery       = "query"
	siteArgument    = "argument"
)
