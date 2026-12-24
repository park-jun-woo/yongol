//ff:func feature=stoa type=util control=sequence
//ff:what argWord — 진단 문구의 인자 종류(매개변수, 요청 본문 필드)
package stoa

// argWord names the kind of an argument in a message.
func argWord(param bool) string {
	if param {
		return "parameter"
	}
	return "request body field"
}
