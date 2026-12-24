//ff:func feature=features type=test control=sequence
//ff:what mergePositions — feature 경로는 번호를 밀고, 버린 테이블 경로는 빼고, 이미 있는 키(루트·tables·features)는 그대로 둔다
package features

import (
	"maps"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMergePositions(t *testing.T) {
	dst := map[string]diagnostic.Pos{"": {File: "dir"}, "tables": {File: "a", Line: 1}, "features": {File: "a", Line: 9}}
	src := map[string]diagnostic.Pos{
		"":                  {File: "b", Line: 1},
		"tables":            {File: "b", Line: 1},
		"tables.posts":      {File: "b", Line: 2},
		"tables.posts.name": {File: "b", Line: 2},
		"tables.users":      {File: "b", Line: 3},
		"features":          {File: "b", Line: 4},
		"features[0].id":    {File: "b", Line: 5},
	}
	mergePositions(dst, src, 2, map[string]bool{"posts": true})
	want := map[string]diagnostic.Pos{
		"":               {File: "dir"},
		"tables":         {File: "a", Line: 1},
		"features":       {File: "a", Line: 9},
		"tables.users":   {File: "b", Line: 3},
		"features[2].id": {File: "b", Line: 5},
	}
	if !maps.Equal(dst, want) {
		t.Errorf("%v", dst)
	}
}
