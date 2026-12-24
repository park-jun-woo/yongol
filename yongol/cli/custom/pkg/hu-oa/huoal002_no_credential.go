//ff:func feature=huoa type=rule control=iteration dimension=1
//ff:what HUOAL-002 — 보호 op(실효 보안 있음)를 부르는 Hurl 요청이 인증 정보를 싣지 않고, 같은 파일 앞에 쿠키를 받을 로그인 단계도 없다
package huoa

import "fmt"

// huoal002NoCredential reports, at the request, each call of a protected
// operation (needsCredential) that carries no credential itself
// (hasCredential) and that the cookie jar of its file cannot have signed
// in: Hurl keeps the cookies a file receives for its later requests, so a
// file that sends no Authorization header (bearerFiles) is taken as
// signed in after its first 2xx call of a public operation, the only kind
// a file can get its first token from. Variables and cookies do not cross
// files, so each file has to sign in again. In a project that issues API
// keys the key header of the operation is a credential too (carriesKey).
func huoal002NoCredential(in *input) []finding {
	bearer := bearerFiles(in.Calls)
	signedIn := map[string]bool{}
	var out []finding
	for _, c := range in.Calls {
		if !(in.Keys && carriesKey(c)) && needsCredential(c, signedIn[c.File], bearer[c.File]) {
			out = append(out, finding{Pos: c.Entry.Request.Pos, Message: fmt.Sprintf("%s needs a token (OpenAPI security) and the request carries none: no Authorization or Cookie header, no [Cookies], no earlier sign-in in this file", opLabel(*c.Op)), Advice: "sign in earlier in the same file and send the token (Authorization: Bearer {{token}}, or the cookie the sign-in sets), or expect HTTP 401"})
		}
		if c.Op != nil && !c.Op.Protected && expectedClass(c) == 2 {
			signedIn[c.File] = true
		}
	}
	return out
}
