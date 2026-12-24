//ff:func feature=manifest type=parser control=sequence
//ff:what appBlock — manifest 루트의 모르는 키가 kebab 이름이고 은퇴 키가 아니며 값이 매핑(또는 빈 값)이면 Manifest.Apps[이름]으로 읽는다(app 블록)
package manifest

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// appBlock decodes the unknown key name of the mapping at path into
// v.Apps[name] when v is the Manifest root, name is a lower-case kebab
// name, no retired root key has that name and the value is a mapping or
// empty: the block of the app folder specs/<name>/ (key paths
// <name>.route_prefix …). It reports whether it took the key; any other
// unknown key, a scalar or list value included (a misspelt kind: x), stays
// MFP-003.
func (d *decoder) appBlock(path, name string, val *yaml.Node, v reflect.Value) bool {
	if path != "" || v.Type() != reflect.TypeOf(Manifest{}) || !appNamePattern.MatchString(name) || retiredKeys[name] != "" || !appBlockValue(val) {
		return false
	}
	apps := v.FieldByName("Apps")
	if apps.IsNil() {
		apps.Set(reflect.MakeMap(apps.Type()))
	}
	elem := reflect.New(apps.Type().Elem()).Elem()
	d.value(val, name, elem)
	apps.SetMapIndex(reflect.ValueOf(name), elem)
	return true
}
