//ff:func feature=tangdown type=test control=sequence
//ff:what featuresPos — 출처 없는 카탈로그는 영 위치, 있으면 키 경로(없으면 조상)의 위치를 준다
package tangdown

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFeaturesPos(t *testing.T) {
	if got := featuresPos(&features.Document{}, "features[0].ops[0].op"); got != (diagnostic.Pos{}) {
		t.Errorf("no source: %+v", got)
	}
	op := diagnostic.Pos{File: "features.yaml", Line: 5, Col: 7}
	f := &features.Document{Source: &features.Source{File: "features.yaml", Positions: map[string]diagnostic.Pos{"features[0].ops[0]": op}}}
	if got := featuresPos(f, "features[0].ops[0].op"); got != op {
		t.Errorf("source: %+v, want %+v", got, op)
	}
}
