//ff:func feature=openapi type=rule control=selection
//ff:what keyProblem — 생성 서버가 받을 수 없는 API 키 요구의 문구와 조언(괜찮으면 빈 문자열)
package openapi

import "strings"

func keyProblem(use KeyUse) (msg, advice string) {
	switch {
	case len(use.Ignored) > 0:
		return "uses the apiKey scheme " + strings.Join(use.Ignored, ", ") + ", which the generated server reads no key from", "Declare the scheme as {type: apiKey, in: header, name: X-API-Key}: a header other than Authorization"
	case use.Mixed:
		return "requires an API key together with another scheme", "Write each scheme as an alternative of its own: security: [{bearerAuth: []}, {apiKey: []}]"
	case len(use.Headers) > 1:
		return "takes API keys from several headers (" + strings.Join(use.Headers, ", ") + ")", "Use one API key scheme for the operation"
	}
	return "", ""
}
