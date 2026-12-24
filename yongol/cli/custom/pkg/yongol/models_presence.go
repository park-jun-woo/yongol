//ff:func feature=orchestrator type=util control=iteration dimension=1
//ff:what modelsPresence — DB 폴더들(dbs/<name>/)의 models/ 중 가장 채워진 상태(없으면 없음)
package yongol

import (
	"os"
	"path/filepath"
)

// modelsPresence is the presence of the Models SSOT: the fullest state of
// the models/ folders of the database folders inside dbs (absent when dbs
// or every models/ is missing).
func modelsPresence(dbs string) SSOTPresence {
	out := SSOTAbsent
	entries, _ := os.ReadDir(dbs)
	for _, e := range entries {
		if p := presenceOf(filepath.Join(dbs, e.Name(), modelsDir)); p > out {
			out = p
		}
	}
	return out
}
