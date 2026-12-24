//ff:func feature=manifest type=util control=iteration dimension=2
//ff:what AppDirs — specs 폴더 바로 아래에서 app 폴더(api/·services/·frontend/·style.css·tests/·features.yaml 중 하나를 담은 폴더)를 이름 순으로. 공용 폴더(dbs·internal)·숨은 폴더 제외
package manifest

import (
	"os"
	"path/filepath"
	"strings"
)

// AppDirs lists, in name order, the direct subfolders of the specs folder
// specsDir that hold any app entry (api/, services/, frontend/,
// style.css, tests/, features.yaml): the app folders. The shared folders (dbs, internal)
// and hidden folders are never one. The list holds every other such
// folder, names that are not valid app names included (AppName says why,
// MFV-067 rejects them). An unreadable specsDir gives nil.
func AppDirs(specsDir string) []string {
	entries, err := os.ReadDir(specsDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") || name == SharedDBsDir || name == SharedInternalDir {
			continue
		}
		if hasAppItem(filepath.Join(specsDir, name)) {
			out = append(out, name)
		}
	}
	return out
}
