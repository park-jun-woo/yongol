//ff:func feature=cli type=util control=selection
//ff:what tangdownSpecs — PATH(services 폴더, app 폴더, services 아래 파일)에서 services를 담은 app 폴더와 남길 파일을 정한다. 맞지 않으면 YGP-002 진단
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// tangdownSpecs returns the app folder (the directory holding services/) to
// give tangdown.ParseDir and, for
// a file, the file whose diagnostics to keep. A directory that neither is
// nor holds services/, or a file outside every services/, is one YGP-002
// diagnostic (file outside the services layout) at path.
func tangdownSpecs(path string, isDir bool) (specs, only string, diags []diagnostic.Diagnostic) {
	clean := filepath.Clean(path)
	switch {
	case isDir && filepath.Base(clean) == tangdown.ServicesDir:
		return filepath.Dir(clean), "", nil
	case isDir:
		return clean, "", hasServices(clean)
	}
	root := servicesAncestor(clean)
	if root == "" {
		return "", "", []diagnostic.Diagnostic{layoutDiag(path, path+" is not under a "+tangdown.ServicesDir+"/ directory")}
	}
	return filepath.Dir(root), clean, nil
}
