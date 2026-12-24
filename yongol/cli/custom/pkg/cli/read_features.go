//ff:func feature=cli type=parser control=selection
//ff:what readFeatures — features 카탈로그 하나를 읽고 잠금 자리(app 폴더)를 정한다: 부모에 manifest.yaml이 있는 폴더는 app 폴더(manifest features 지정, 없으면 features.yaml), 그 밖의 파일·폴더는 그 자체가 카탈로그
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readFeatures reads one features catalog at path and returns it with the
// app folder that holds its .yongol lock ("" when there is none). A
// directory whose parent holds manifest.yaml is an app folder specs/<app>,
// and its catalog is the one manifest.yaml names in features (default
// features.yaml), relative to the app folder. Nothing else is guessed:
// any other directory is a features folder and a file is a features file
// (features.ParsePath checks the .yaml extension and that the folder holds
// no manifest.yaml); their app folder is found by appFolder. A specs
// directory (it holds manifest.yaml) is read app by app by checkFeatures.
func readFeatures(path string, isDir bool) (*features.Document, []diagnostic.Diagnostic, string) {
	clean := filepath.Clean(path)
	switch {
	case isDir && isFile(filepath.Dir(clean), manifestFile):
		doc, diags := features.ParseDir(clean, specsManifest(filepath.Dir(clean)).Features)
		return doc, diags, clean
	default:
		doc, diags := features.ParsePath(path)
		return doc, diags, appFolder(clean)
	}
}
