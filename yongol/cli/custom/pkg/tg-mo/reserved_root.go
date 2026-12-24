//ff:func feature=tgmo type=util control=sequence
//ff:what reservedRoot — 맥락 키가 예약 루트(request, query, current-claim, client, message)인가
package tgmo

import "slices"

// reservedRoot reports whether key is a reserved context root, which the
// generated bridge fills with a whole map (request, query, current-claim,
// client, message).
func reservedRoot(key string) bool {
	return slices.Contains([]string{"request", "query", "current-claim", "client", "message"}, key)
}
