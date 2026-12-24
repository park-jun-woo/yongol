//ff:func feature=manifest type=util control=sequence
//ff:what AppName — app 이름 판정: 소문자 kebab이고 manifest 루트 키·공용 폴더(dbs·internal) 이름이 아니면 ""(문제 없음), 아니면 이유
package manifest

import (
	"reflect"
	"regexp"
)

// appNamePattern is a lower-case kebab name: a letter, then letters and
// digits, words joined by single hyphens.
var appNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// AppName says why name cannot be an app name, "" when it can: it must be
// a lower-case kebab name, and neither a manifest root key (its block
// would be that key) nor a shared folder of the specs folder (dbs,
// internal).
func AppName(name string) string {
	switch {
	case !appNamePattern.MatchString(name):
		return "is not a lower-case kebab name"
	case name == SharedDBsDir || name == SharedInternalDir:
		return "is a shared folder of the specs folder"
	}
	if _, root := fieldIndex(reflect.TypeOf(Manifest{}))[name]; root {
		return "is a manifest root key"
	}
	return ""
}
