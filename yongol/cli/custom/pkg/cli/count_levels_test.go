//ff:func feature=cli type=test control=sequence
//ff:what countLevels — check와 lint를 따로 센다
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCountLevels(t *testing.T) {
	c, l := countLevels([]diagnostic.Diagnostic{{Level: diagnostic.LevelCheck}, {Level: diagnostic.LevelLint}, {Level: diagnostic.LevelLint}})
	if c != 1 || l != 2 {
		t.Errorf("%d %d", c, l)
	}
}
