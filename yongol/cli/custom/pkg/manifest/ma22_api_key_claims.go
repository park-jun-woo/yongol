//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what ma22APIKeyClaims — api_key가 있는데 ID 클레임이 없거나, 클레임 키가 API 키의 값(api-key-id, scopes)과 겹친다
package manifest

// ma22APIKeyClaims finds claims an API key cannot work with: no ID claim
// (the key's user_id is matched with its column), or a claim that takes the
// name of a value only a key has.
func ma22APIKeyClaims(in *input) []Finding {
	if in.m.APIKeys() == nil {
		return nil
	}
	claims := in.m.Backend.Auth.Claims
	var out []Finding
	if _, ok := claims["ID"]; !ok {
		out = append(out, Finding{Path: "backend.auth.api_key", Message: "auth.api_key needs an ID claim: user_id of the key table is matched with its column"})
	}
	for _, field := range sortedKeys(claims) {
		if key := claims[field].Key; isKeyClaim(key) {
			out = append(out, Finding{Path: "backend.auth.claims." + field, Message: "claim key " + quote(key) + " is the name of a value of the API key itself (api-key-id, scopes)"})
		}
	}
	return out
}
