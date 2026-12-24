//ff:func feature=style type=util control=sequence
//ff:what mapsKeys — 맵 키 반복자
package style

import (
	"iter"
	"maps"
)

// mapsKeys returns an iterator over the keys of m.
func mapsKeys[V any](m map[string]V) iter.Seq[string] {
	return maps.Keys(m)
}
