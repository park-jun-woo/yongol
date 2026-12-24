//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 언어 짝 생성 — tangdown testdata 예제의 한국어·영어 표면이 같은 업무 함수 자리와 바이트까지 같은 Go 코드를 내는지 본다
package generate

import (
	"reflect"
	"testing"
)

func TestPairGenerate(t *testing.T) {
	for _, p := range []string{"zenflow", "gozhip"} {
		koTree, koFlows := pairTree(t, "../tangdown/testdata/"+p, "ko")
		enTree, enFlows := pairTree(t, "../tangdown/testdata/en/"+p, "en")
		if len(koTree) == 0 || !reflect.DeepEqual(koTree, enTree) || !reflect.DeepEqual(koFlows, enFlows) {
			t.Errorf("%s: ko and en generate differently (%d, %d files)", p, len(koTree), len(enTree))
		}
	}
}
