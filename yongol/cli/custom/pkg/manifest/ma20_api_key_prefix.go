//ff:func feature=manifest type=rule control=sequence
//ff:what ma20APIKeyPrefix — auth.api_key.prefix가 비었거나 꼴이 틀렸다
package manifest

import "regexp"

// keyPrefix is the form of an API key prefix.
var keyPrefix = regexp.MustCompile(`^[a-z][a-z0-9]*_$`)

// ma20APIKeyPrefix finds an api_key block whose prefix is missing or not a
// lower-case word followed by one underscore.
func ma20APIKeyPrefix(in *input) []Finding {
	k := in.m.APIKeys()
	if k == nil || keyPrefix.MatchString(k.Prefix) {
		return nil
	}
	return []Finding{{Path: "backend.auth.api_key.prefix", Message: "auth.api_key.prefix " + quote(k.Prefix) + " must be a lower-case word and an underscore ([a-z][a-z0-9]*_)"}}
}
