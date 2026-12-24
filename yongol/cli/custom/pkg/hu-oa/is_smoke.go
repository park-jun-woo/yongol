//ff:func feature=huoa type=util control=sequence
//ff:what isSmoke — 파일 이름이 smoke.hurl(대소문자 무시)이면 참
package huoa

import (
	"path/filepath"
	"strings"
)

// isSmoke reports whether path names a smoke.hurl, the basic test that
// calls every operation once (the extension is matched case-insensitively,
// as the hurl package reads .hurl files).
func isSmoke(path string) bool {
	return strings.EqualFold(filepath.Base(filepath.ToSlash(path)), "smoke.hurl")
}
