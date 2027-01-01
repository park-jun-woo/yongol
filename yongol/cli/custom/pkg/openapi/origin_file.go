//ff:func feature=openapi type=util control=sequence
//ff:what originFile — kin-openapi가 Origin에 적는 파일 문자열(URL)을 파일 경로로(스킴 있는 주소·못 읽는 문자열은 그대로)
package openapi

import (
	"net/url"
	"path/filepath"
	"strings"
)

// originFile turns the file string kin-openapi records in an origin (the
// location URL, "a%20b.yaml") back into the file path. A string with a
// scheme or one that does not parse as a URL is returned unchanged.
func originFile(file string) string {
	if u, err := url.Parse(file); err == nil && u.Scheme == "" {
		// url.URL.String prefixes a Windows drive path with "./" so
		// the drive letter cannot be mistaken for a URL scheme.
		if p, ok := strings.CutPrefix(u.Path, "./"); ok && filepath.IsAbs(p) && filepath.VolumeName(p) != "" {
			return filepath.FromSlash(p)
		}
		return u.Path
	}
	return file
}
