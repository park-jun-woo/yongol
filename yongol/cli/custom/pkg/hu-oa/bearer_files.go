//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what bearerFiles — {{host}} 요청 가운데 Authorization 헤더를 싣는 요청이 있는 파일 집합(토큰을 헤더로 보내는 파일)
package huoa

// bearerFiles returns the files where some request to {{host}} carries an
// Authorization header: such a file sends its token in the header, not
// through the cookie jar.
func bearerFiles(calls []call) map[string]bool {
	out := map[string]bool{}
	for _, c := range calls {
		if hasHeader(c.Entry.Request, "Authorization") {
			out[c.File] = true
		}
	}
	return out
}
