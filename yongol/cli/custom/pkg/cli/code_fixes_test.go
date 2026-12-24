//ff:func feature=cli type=test control=iteration dimension=1
//ff:what codeFixes — 모든 SSOT 코드와 교차 검사 코드, yongl 자체 코드(YGC), 사용자 코드(TS)의 fix가 들어 있다
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/hu-oa"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCodeFixes(t *testing.T) {
	fixes := codeFixes()
	for _, code := range []string{features.CodeRead, schema.CodeRead, CodeUnknownCommand, "TSP-001", huoa.CodeHUOAV004} {
		if fixes[code] == "" {
			t.Errorf("%s: no fix", code)
		}
	}
}
