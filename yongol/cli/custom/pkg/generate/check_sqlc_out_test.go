//ff:func feature=generate type=test control=iteration dimension=1
//ff:what checkSQLCOut 시험 — 출력이 backend/internal/db면 통과, 다른 곳·항목 없음·읽기 실패는 오류
package generate

import (
	"path/filepath"
	"testing"
)

func TestCheckSQLCOut(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"ok/sqlc.yaml":    "version: \"2\"\nsql:\n  - gen: {go: {out: ../arts/backend/internal/db}}\n",
		"other/sqlc.yaml": "version: \"2\"\nsql:\n  - gen: {go: {out: ../elsewhere}}\n",
		"empty/sqlc.yaml": "version: \"2\"\n",
	})
	backend := filepath.Join(dir, "arts", "backend")
	if err := checkSQLCOut(filepath.Join(dir, "ok"), backend); err != nil {
		t.Fatal(err)
	}
	for _, specs := range []string{"other", "empty", "none"} {
		if err := checkSQLCOut(filepath.Join(dir, specs), backend); err == nil {
			t.Errorf("%s: want an error", specs)
		}
	}
}
