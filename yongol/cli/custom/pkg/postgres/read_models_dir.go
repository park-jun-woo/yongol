//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what readModelsDir — models 폴더를 models/<featureId>/*.sql 배치로 읽는다(feature 폴더 이름 순, 그 안 파일 이름 순). 배치 위반은 MOP-010·011·012, 읽기 실패는 MOP-001
package postgres

import (
	"os"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readModelsDir reads the Models folder dir, whose layout is fixed:
// models/<featureId>/*.sql and nothing deeper. Each entry of dir is sorted
// by modelsEntry (feature folders are read by readFeatureDir); os.ReadDir
// gives name order, so sources come in path order. A dir that cannot be
// read is MOP-001.
func readModelsDir(dir string) ([]source, []diagnostic.Diagnostic) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: dir}, schema.CodeQueryRead, err.Error())}
	}
	var srcs []source
	var diags []diagnostic.Diagnostic
	for _, e := range entries {
		s, d := modelsEntry(dir, e)
		srcs = append(srcs, s...)
		diags = append(diags, d...)
	}
	return srcs, diags
}
