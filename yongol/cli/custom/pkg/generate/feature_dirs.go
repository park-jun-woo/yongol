//ff:func feature=generate type=util control=iteration dimension=1
//ff:what featureDirs — DB 폴더 models/ 아래 feature 폴더들(models/<featureId>, 이름 순, "."으로 시작하는 것은 뺌)
package generate

import (
	"os"
	"path/filepath"
	"strings"
)

// featureDirs returns models/<featureId> for every folder under
// <dbDir>/models, in name order, leaving out names that start with ".".
// A missing models folder has none.
func featureDirs(dbDir string) []string {
	entries, err := os.ReadDir(filepath.Join(dbDir, "models"))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			out = append(out, "models/"+e.Name())
		}
	}
	return out
}
