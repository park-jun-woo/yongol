//ff:func feature=manifest type=helper control=sequence
//ff:what brandObservations — 경로 판정과 확장자 판정이 공유하는 브랜드 파일 관측값
package manifest

import (
	"path"
	"strings"
)

func brandObservations(a brandAsset) map[string]any {
	return map[string]any{
		"key":       a.Key,
		"path":      a.Path,
		"clean":     path.Clean(a.Path),
		"url":       isURL(a.Path),
		"absolute":  path.IsAbs(a.Path),
		"volume":    len(a.Path) > 1 && a.Path[1] == ':',
		"backslash": strings.Contains(a.Path, "\\"),
		"extension": strings.ToLower(path.Ext(a.Path)),
	}
}
