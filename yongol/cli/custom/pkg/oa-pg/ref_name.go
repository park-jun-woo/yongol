//ff:func feature=oapg type=util control=sequence
//ff:what refName — $ref의 마지막 조각(#/components/schemas/Building → Building)
package oapg

import "strings"

// refName is the last segment of a $ref: the components.schemas name of
// "#/components/schemas/Building".
func refName(ref string) string {
	return ref[strings.LastIndexByte(ref, '/')+1:]
}
