//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what bodyKeys — JSON 객체 본문의 최상위 키 집합과 참(자리표시자 키가 하나라도 있으면 거짓)
package huoa

import "github.com/park-jun-woo/yongol/pkg/hurl"

// bodyKeys returns the top-level keys of the JSON object v, and false
// when a key holds a placeholder (the full key set is then not known).
func bodyKeys(v *hurl.JSONValue) (map[string]bool, bool) {
	keys := map[string]bool{}
	for _, m := range v.Members {
		k, ok := templateText(m.Key)
		if !ok {
			return nil, false
		}
		keys[k] = true
	}
	return keys, true
}
