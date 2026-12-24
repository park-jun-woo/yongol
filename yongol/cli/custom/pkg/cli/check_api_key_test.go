//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckAPIKey — backend.auth.api_key와 DDL·sqlc.yaml·OpenAPI·TANGDOWN의 교차 검사: 올바른 명세는 깨끗하고, 한 곳을 깨뜨리면 그 코드가 난다. 블록이 없으면 새 검사가 돌지 않는다
package cli

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckAPIKey(t *testing.T) {
	const (
		man, api, keys, sqlc = "manifest.yaml", "shop/api/openapi.yaml", "dbs/main/api_keys.sql", "dbs/main/sqlc.yaml"
		issue                = "shop/services/account/IssueKey.md"
		block                = "    api_key: {prefix: shop_, table: api_keys}\n"
		either               = "[{bearerAuth: []}, {apiKey: [\"keys:read\"]}]"
		claim                = `맥락["current-claim"]["id"]`
		header               = "{type: apiKey, in: header, name: X-API-Key}"
		who                  = "shop/services/account/WhoAmI.md"
	)
	good := maps.Clone(apiKeySpecs)
	noSchema := []string{"dbs/main/users.sql", keys, "dbs/main/models/account/api_keys.sql", sqlc}
	for _, c := range []struct {
		name string
		edit []string // file, from, to; repeated
		drop []string
		want string // the codes, space separated
		text string
	}{
		{"good", nil, nil, "", ""},
		{"no table at all", []string{issue, issueSteps, plainSteps}, noSchema, "PGMFV-001 PGMFV-005", "api_keys"},
		{"no sqlc.yaml", nil, []string{sqlc}, "PGMFV-005", "sqlc.yaml"},
		{"another table", []string{man, "table: api_keys", "table: keys"}, nil, "PGMFV-005", "keys"},
		{"no unique hash", []string{keys, "key_hash TEXT NOT NULL UNIQUE", "key_hash TEXT NOT NULL"}, nil, "PGMFV-006", "key_hash"},
		{"key and token together", []string{api, either, "[{bearerAuth: [], apiKey: []}]"}, nil, "OAMFV-001", "API key together"},
		{"key claims without the scheme", []string{api, either, "[{bearerAuth: []}]", "shop/services/account/WhoAmI.md", claim, `맥락["current-claim"]["api-key-id"]`}, nil, "TGMFV-001", "api-key-id"},
		{"key claims with the scheme", []string{"shop/services/account/WhoAmI.md", claim, `맥락["current-claim"]["api-key-id"]`}, nil, "", ""},
		{"no block", []string{man, block, ""}, nil, "YGV-034", "yongol/apikey"},
		{"no block, no reference", []string{man, block, "", api, either, "[{bearerAuth: [], apiKey: []}]", issue, issueSteps, plainSteps}, noSchema, "", ""},
		{"bearer keys", []string{api, header, "{type: http, scheme: bearer, bearerFormat: shop_}", who, claim, `맥락["current-claim"]["api-key-id"]`}, nil, "", ""},
		{"bearer keys of another prefix", []string{api, header, "{type: http, scheme: bearer, bearerFormat: own_}"}, nil, "OAMFV-001", "own_"},
		{"bearer keys without the block", []string{man, block, "", api, header, "{type: http, scheme: bearer, bearerFormat: own_}", who, claim, `맥락["current-claim"]["api-key-id"]`, issue, issueSteps, plainSteps}, noSchema, "", ""},
	} {
		specs := editedSpecs(t, good, c.edit)
		if slices.Contains(c.drop, keys) {
			specs[issue] = strings.Replace(specs[issue], issueSees, plainSees, 1)
		}
		for _, name := range c.drop {
			delete(specs, name)
		}
		ds := checkAll(yongol.ParseAll(writeTree(t, specs)), "")
		got := strings.Fields(strings.ReplaceAll(codesText(ds), ",", " "))
		got = slices.DeleteFunc(got, func(code string) bool { return code[len(code)-5] == 'L' }) // lints are not what this test is about
		slices.Sort(got)
		if strings.Join(slices.Compact(got), " ") != c.want || !strings.Contains(codesMessages(ds), c.text) {
			t.Errorf("%s: want %q with %q, got %v", c.name, c.want, c.text, ds)
		}
	}
}
