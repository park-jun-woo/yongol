//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what sizesText — 크기 목록을 "16×16, 32×32" 꼴 글로
package manifest

import (
	"image"
	"strconv"
	"strings"
)

// sizesText writes sizes as "16×16, 32×32".
func sizesText(sizes []image.Point) string {
	parts := make([]string, len(sizes))
	for i, s := range sizes {
		parts[i] = strconv.Itoa(s.X) + "×" + strconv.Itoa(s.Y)
	}
	return strings.Join(parts, ", ")
}
