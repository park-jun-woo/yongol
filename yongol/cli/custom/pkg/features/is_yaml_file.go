//ff:func feature=features type=util control=sequence
//ff:what isYAMLFile — 파일 이름이 .yaml로 끝나는지(소문자 그대로. .yml·.YAML은 아니다)
package features

import "path/filepath"

// isYAMLFile reports whether name ends in .yaml, the one extension of a
// catalog file. The extension is compared as written: features.yml and
// features.YAML are not catalog files (and are reported).
func isYAMLFile(name string) bool {
	return filepath.Ext(name) == ".yaml"
}
