//ff:func feature=orchestrator type=util control=sequence
//ff:what sharedPresences — 모든 app이 함께 쓰는 SSOT(Manifest, DDL, Models)마다 자리의 상태
package yongol

import "path/filepath"

// sharedPresences gives the presence of every SSOT kind shared by the
// apps, at its fixed place under specs: manifest.yaml, the dbs/ folder of
// the databases (DDL) and the fullest models/ folder among them
// (modelsPresence). The app kinds are per app (App.Presences).
func sharedPresences(specs string) map[SSOTKind]SSOTPresence {
	return map[SSOTKind]SSOTPresence{
		KindManifest: presenceOf(filepath.Join(specs, manifestFile)),
		KindDDL:      presenceOf(filepath.Join(specs, dbsDir)),
		KindModels:   modelsPresence(filepath.Join(specs, dbsDir)),
	}
}
