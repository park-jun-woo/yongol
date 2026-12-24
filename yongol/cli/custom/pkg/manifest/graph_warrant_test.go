//ff:func feature=manifest type=test control=sequence
//ff:what graph.warrant — 같은 (불변식, 수준)은 같은 노드, 수준이 다르면 다른 노드
package manifest

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestGraphWarrant(t *testing.T) {
	gr := &graph{g: tangine.NewGraph("t"), warrants: map[node]*tangine.Rule{}}
	a := gr.warrant(IAuth, diagnostic.LevelCheck)
	if gr.warrant(IAuth, diagnostic.LevelCheck) != a {
		t.Error("same invariant and level must reuse the warrant")
	}
	if gr.warrant(IAuth, diagnostic.LevelLint) == a {
		t.Error("lint rebuttals must attack a separate warrant")
	}
}
