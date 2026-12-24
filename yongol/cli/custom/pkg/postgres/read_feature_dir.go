//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what readFeatureDir — feature 폴더 models/<featureId>/ 바로 아래 항목을 이름 순으로 가려 *.sql을 읽는다(읽지 못한 폴더는 MOP-001)
package postgres

import (
	"os"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readFeatureDir reads the feature folder dir (models/<feature>/): each
// entry, in name order, is sorted by featureEntry. A folder that cannot
// be read is MOP-001.
func readFeatureDir(dir, feature string) ([]source, []diagnostic.Diagnostic) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: dir}, schema.CodeQueryRead, err.Error())}
	}
	var srcs []source
	var diags []diagnostic.Diagnostic
	for _, e := range entries {
		s, d := featureEntry(dir, feature, e)
		srcs = append(srcs, s...)
		diags = append(diags, d...)
	}
	return srcs, diags
}
