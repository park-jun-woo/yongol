//ff:func feature=huoa type=test-helper control=sequence
//ff:what testInput — 시험용 Hurl 원문(tests/smoke.hurl)과 OpenAPI 원문을 규칙 입력으로 펼친다
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// testInput parses hsrc as tests/smoke.hurl and asrc as the OpenAPI
// document of the app shop, and flattens both into the rule input.
func testInput(t *testing.T, hsrc, asrc string) *input {
	t.Helper()
	return newInput([]hurl.File{parseHurl(t, "tests/smoke.hurl", hsrc)}, map[string]*openapi.Document{"shop": parseAPI(t, asrc)})
}
