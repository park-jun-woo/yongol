//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what api_key 진단: 블록 없음·빈 블록, 접두어 꼴, 빠진 테이블, ID 클레임 없음, 키의 값과 겹치는 클레임, 모르는 키
package manifest

import (
	"slices"
	"strings"
	"testing"
)

func TestCheckAPIKey(t *testing.T) {
	const good = "      ID: id:int64\n    api_key: {prefix: shop_, table: api_keys}\n"
	for _, tc := range []struct{ claims, want string }{ // want: the codes, sorted
		{"      ID: id:int64\n", ""},
		{"      ID: id:int64\n    api_key:\n", ""},
		{good, ""},
		{strings.Replace(good, "shop_", "shop1_", 1), ""},
		{strings.Replace(good, "shop_", "shop", 1), "MFV-081"},
		{strings.Replace(good, "shop_", "Shop_", 1), "MFV-081"},
		{strings.Replace(good, "shop_", "my_shop_", 1), "MFV-081"},
		{strings.Replace(good, "shop_", "1shop_", 1), "MFV-081"},
		{strings.Replace(good, "prefix: shop_, ", "", 1), "MFV-081"},
		{strings.Replace(good, ", table: api_keys", "", 1), "MFV-082"},
		{strings.Replace(good, "api_keys", "' '", 1), "MFV-082"},
		{"      ID: id:int64\n    api_key: {}\n", "MFV-081 MFV-082"},
		{strings.Replace(good, "ID: id:int64", "Email: email:string", 1), "MFL-001 MFV-083"},
		{"      Scopes: 'scopes:[]string'\n" + good, "MFV-083"},
		{"      Key: api_key_id:int64\n" + good, "MFV-083"},
		{"      Key: apiKeyId:int64\n" + good, "MFV-083"},
		{strings.Replace(good, "table:", "ttl: 1h, table:", 1), "MFP-003"},
	} {
		auth := "  auth:\n    type: jwt\n    mode: bearer\n    user_table: users\n    claims:\n" + tc.claims
		src := baseManifest(auth, "  rate_limit:\n    Login: {rate: 5, period: 1m}\n  http: {trusted_proxies: ['10.0.0.0/8']}\n", "")
		var codes []string
		for _, d := range specsDiagsBare(t, src) {
			codes = append(codes, d.Code)
		}
		slices.Sort(codes)
		if got := strings.Join(slices.Compact(codes), " "); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.claims, got, tc.want)
		}
	}
}
