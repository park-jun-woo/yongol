//ff:func feature=openapi type=parser control=sequence
//ff:what refInMessage — kin-openapi 적재 오류 문구에서 실패한 $ref 값을 꺼낸다(없으면 "")
package openapi

import "regexp"

// reRef matches the quoted reference in kin-openapi's $ref errors:
// `error resolving reference "x.yaml#/A"`, `in URI: "#/components/..."`,
// `bad data in "#/..."`, `cannot parse reference: "..."`, `unexpected ref
// fragment "..."`, `fields next to $ref "..."`.
var reRef = regexp.MustCompile(`(?:reference:? |URI:? |URI |bad data in |ref fragment |\$ref )"([^"]*)"`)

// refInMessage returns the $ref value a load error is about, or "".
func refInMessage(msg string) string {
	m := reRef.FindStringSubmatch(msg)
	if m == nil {
		return ""
	}
	return m[1]
}
