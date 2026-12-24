//ff:func feature=generate type=util control=iteration dimension=1
//ff:what apiKeyQuery — 해시로 살아 있는 API 키를 찾아 맥락 current-claim의 JSON 객체를 돌려주는 SQL
package generate

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// apiKeyQuery is the SQL that finds the key whose hash is $1, neither
// revoked nor expired, and returns 맥락["current-claim"] as one JSON object:
// the declared claims from the owner's user_table row (kebab keys), the id
// of the key and its scopes. The claim sid is left out: a key belongs to
// no session.
func apiKeyQuery(a *manifest.Auth) string {
	fields := []string{`'api-key-id', k."id"`, `'scopes', k."scopes"`}
	for _, field := range sortedFields(a.Claims) {
		if key := a.Claims[field].Key; key != "sid" {
			fields = append(fields, "'"+strings.ReplaceAll(kebabName(key), "'", "''")+"', u."+sqlName(key))
		}
	}
	return "SELECT json_build_object(" + strings.Join(fields, ", ") + ")::text" +
		" FROM " + sqlTable(a.APIKey.Table) + " k JOIN " + sqlTable(a.UserTable) + " u ON u." + sqlName(a.Claims["ID"].Key) + ` = k."user_id"` +
		` WHERE k."key_hash" = $1 AND k."revoked_at" IS NULL AND (k."expires_at" IS NULL OR k."expires_at" > now())`
}
