//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what GrammarModels — 문법서의 바른 예(sql ok 블록, 경로 dbs/<DB>/models/<featureId>/x.sql)를 specs 아래에 써서 그 models 폴더를 ParseQueryDir 하면 진단이 하나도 없다
package postgres

import (
	"path/filepath"
	"testing"
)

func TestGrammarModels(t *testing.T) {
	blocks := okBlocks(GrammarModels)
	if len(blocks) == 0 {
		t.Fatal("GRAMMAR_MODELS.md has no ok block")
	}
	// Every block names its path, dbs/<DB>/models/<featureId>/<file>.sql, so the
	// folders returned are feature folders; their parent is the models
	// folder the parser takes.
	for _, dir := range okBlockDirs(t, blocks) {
		models := filepath.Dir(filepath.Clean(dir))
		queries, diags := ParseQueryDir(models)
		if filepath.Base(models) != "models" || len(queries) == 0 || len(diags) != 0 {
			t.Errorf("%s: %d queries, diagnostics %v", models, len(queries), diags)
		}
	}
}
