//ff:func feature=style type=util control=selection
//ff:what sizeRank — T셔츠 크기 키의 순위(base는 md와 같다), 크기 이름이 아니면 -1
package style

import "slices"

// sizeRank returns the order of a T-shirt size key, "base" ranking as
// "md"; -1 when key is not a size name.
func sizeRank(key string) int {
	switch key {
	case "base":
		return slices.Index(sizeNames, "md")
	default:
		return slices.Index(sizeNames, key)
	}
}
