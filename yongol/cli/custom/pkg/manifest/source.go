//ff:type feature=manifest type=model
//ff:what Source — manifest.yaml 원문에서 각 키 경로가 적힌 위치
package manifest

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Source records where each decision was written. It is not a decision
// itself, so it lives beside Manifest rather than inside it.
//
// Positions is keyed by the dotted key path ("backend.auth.mode",
// "backend.rate_limit.Login.rate", "backend.http.trusted_proxies[0]"); the
// position is that of the mapping key, or of the item for sequence items.
// The root path "" is the start of the document.
type Source struct {
	File      string
	Positions map[string]diagnostic.Pos
}
