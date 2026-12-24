//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what md10AppName — app 폴더 이름이나 app 블록 키가 app 이름이 될 수 없다(kebab 아님, manifest 루트 키, 공용 폴더 dbs·internal)
package manifest

import (
	"reflect"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// md10AppName finds an app folder (Options.Dir known) or an app block
// whose name cannot be an app name (AppName): not a lower-case kebab name,
// a manifest root key, or a shared folder (dbs, internal). A folder has
// no manifest position: its finding is at the document root.
func md10AppName(in *input) []Finding {
	var out []Finding
	for _, n := range sortedKeys(in.m.Apps) {
		if !manifestCase(policy.CheckingMFV067, map[string]any{"name": n, "fields": fieldIndex(reflect.TypeOf(Manifest{}))}) {
			why := AppName(n)
			out = append(out, Finding{Path: n, Message: "app block " + quote(n) + " " + why + "; it cannot name an app"})
		}
	}
	if in.dir == "" {
		return out
	}
	for _, n := range AppDirs(in.dir) {
		if !manifestCase(policy.CheckingMFV067, map[string]any{"name": n, "fields": fieldIndex(reflect.TypeOf(Manifest{}))}) {
			why := AppName(n)
			out = append(out, Finding{Path: "", Message: "app folder " + n + "/ " + why + "; rename it to a lower-case kebab name that is not a manifest root key, dbs or internal"})
		}
	}
	return out
}
