//ff:func feature=postgres type=parser control=selection
//ff:what modelsEntry — models 폴더 바로 아래 항목 하나를 가른다: 폴더는 feature 폴더로 읽고, 숨김·.md는 무시, .sql은 MOP-010, 그 밖의 파일은 MOP-012
package postgres

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// modelsEntry sorts one entry directly inside the models folder dir. A
// folder is a feature folder (its name is the feature id) and is read by
// readFeatureDir. Hidden entries (.gitkeep, editor files) and .md notes
// are ignored. A .sql file here has no feature folder (MOP-010); any
// other file is MOP-012. Nothing is dropped silently.
func modelsEntry(dir string, e fs.DirEntry) ([]source, []diagnostic.Diagnostic) {
	name := e.Name()
	path := filepath.Join(dir, name)
	switch {
	case strings.HasPrefix(name, "."):
		return nil, nil
	case e.IsDir():
		return readFeatureDir(path, name)
	case filepath.Ext(name) == ".md":
		return nil, nil
	case filepath.Ext(name) == ".sql":
		return nil, []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: path}, schema.CodeQueryRootFile, "query file "+name+" sits directly in the models folder; it belongs in models/<featureId>/"+name)}
	default:
		return nil, []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: path}, schema.CodeQueryStrayFile, "file "+name+" in the models folder is neither a .sql query file nor a .md note")}
	}
}
