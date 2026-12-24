//ff:func feature=schema type=test control=sequence
//ff:what CodeInfos — codes_gen.go가 codes.yaml에서 새로 만든 것과 같다(생성물 최신)
package schema

import (
	"os"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfosGenerated(t *testing.T) {
	got, err := os.ReadFile("codes_gen.go")
	if err != nil || string(got) != string(diagnostic.GenerateCodes("schema", CodeInfos())) {
		t.Errorf("codes_gen.go is stale (err %v): regenerate with diagnostic.GenerateCodes", err)
	}
}
