//ff:func feature=manifest type=test control=sequence
//ff:what rule.level — V는 check, L은 lint, 코드 꼴이 아니면 빈 수준
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRuleLevel(t *testing.T) {
	if (rule{ID: "MFV-001"}).level() != diagnostic.LevelCheck || (rule{ID: "MFL-001"}).level() != diagnostic.LevelLint || (rule{ID: "S"}).level() != "" {
		t.Error("wrong rule levels")
	}
}
