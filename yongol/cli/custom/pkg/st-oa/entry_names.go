//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what entryNames — 블록 꼴 data-in·data-out의 이름 집합(없거나 맨 참조 꼴이면 빈 집합)
package stoa

import "github.com/park-jun-woo/stml"

// entryNames is the set of entry names of an object-form block; empty for
// an absent block or the bare form.
func entryNames(b *stml.Block) map[string]bool {
	names := map[string]bool{}
	if b == nil {
		return names
	}
	for _, e := range b.Entries {
		names[e.Name] = true
	}
	return names
}
