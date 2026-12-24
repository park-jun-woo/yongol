//ff:func feature=huoa type=util control=sequence
//ff:what objectBody — 요청 본문이 JSON 객체면 그 값(아니면 nil)
package huoa

import "github.com/park-jun-woo/yongol/pkg/hurl"

// objectBody returns the body of r when it is a JSON object, nil for no
// body or any other body (an array, a string, a multiline text, a file).
func objectBody(r hurl.Request) *hurl.JSONValue {
	if r.Body == nil || r.Body.Kind != hurl.KindJSON || r.Body.JSON == nil || r.Body.JSON.Kind != hurl.JSONObject {
		return nil
	}
	return r.Body.JSON
}
