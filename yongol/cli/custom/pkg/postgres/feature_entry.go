//ff:func feature=postgres type=parser control=selection
//ff:what featureEntry — feature 폴더 안 항목 하나를 가른다: *.sql은 읽어 feature를 붙이고, 숨김·.md는 무시, 하위 폴더는 MOP-011, 그 밖의 파일은 MOP-012, 읽기 실패는 MOP-001
package postgres

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// featureEntry sorts one entry of the feature folder dir
// (models/<feature>/). A .sql file is a model's query file and is read
// with its feature. Hidden entries and .md notes are ignored. A folder is
// one level too deep (MOP-011) and is not read; any other file is
// MOP-012.
func featureEntry(dir, feature string, e fs.DirEntry) ([]source, []diagnostic.Diagnostic) {
	name := e.Name()
	path := filepath.Join(dir, name)
	switch {
	case strings.HasPrefix(name, "."):
		return nil, nil
	case e.IsDir():
		return nil, []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: path}, schema.CodeQueryNestedDir, "folder "+name+" inside models/"+feature+"/ is not read; query files go directly in models/"+feature+"/")}
	case filepath.Ext(name) == ".sql":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: path}, schema.CodeQueryRead, err.Error())}
		}
		return []source{{path: path, src: b, feature: feature}}, nil
	case filepath.Ext(name) == ".md":
		return nil, nil
	default:
		return nil, []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: path}, schema.CodeQueryStrayFile, "file "+name+" in models/"+feature+"/ is neither a .sql query file nor a .md note")}
	}
}
