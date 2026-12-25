//ff:func feature=cli type=test control=iteration dimension=1
//ff:what checkCross — 요청을 받는 같은 앱의 GET 화면에서 실제로 읽은 URL 쿼리만 OATGL-001의 읽기로 인정한다
package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckQueryPage(t *testing.T) {
	const path = "shop/frontend/"
	const page = `<main data-route="/health"><section data-component="greeting" data-in='{name: ctx["query"]["user_code"]}'></section></main>`
	api := strings.Replace(goodOpenAPI, "operationId: Health", "operationId: Health\n      parameters:\n        - {name: user_code, in: query, schema: {type: string, maxLength: 32}}", 1)
	for _, c := range []struct {
		name, markup, contract string
		unread                 int
	}{
		{"page input", page, api, 0},
		{"invalid binding", strings.Replace(page, "</main>", `<section data-fetch="Missing" data-out='ctx["result"]'></section></main>`, 1), api, 1},
		{"wrong page", strings.Replace(page, "/health", "/other", 1), api, 1},
		{"name is exact", strings.Replace(page, "user_code", "user-code", 1), api, 1},
		{"same name header", page, strings.Replace(api, "in: query", "in: header", 1), 1},
		{"literal", strings.Replace(page, `ctx["query"]["user_code"]`, `"user_code"`, 1), api, 1},
		{"other input", page, strings.Replace(api, "      responses:", "        - {name: state, in: query, schema: {type: string}}\n      responses:", 1), 1},
	} {
		fs := yongol.ParseAll(writeTree(t, specsWith(map[string]string{
			"manifest.yaml":                   goodBrandManifest,
			"brand/logo.png":                  goodLogo,
			"shop/api/openapi.yaml":           c.contract,
			path + "index.html":               c.markup,
			path + "components/greeting.yaml": "props:\n  name: {type: string}\n",
			path + "components/greeting.tsx":  `import type {GreetingProps} from '../stml/contracts'; export function Greeting({name}: GreetingProps) {return <output>{name?.data}</output>}`,
			"shop/style.css":                  "@import \"tailwindcss\";\n",
		})))
		if len(fs.ParseDiagnostics) != 0 {
			t.Fatalf("%s parse: %v", c.name, fs.ParseDiagnostics)
		}
		got := checkCross(fs, fs.ParseDiagnostics)
		if c.name == "invalid binding" {
			if text := codesText(got); !strings.Contains(text, "STOAV-010") || !strings.Contains(text, "OATGL-001") {
				t.Errorf("invalid page hid unread input: %v", got)
			}
			continue
		}
		if len(got) != c.unread || strings.Count(codesText(got), "OATGL-001") != c.unread {
			t.Errorf("%s: want %d unread, got %v", c.name, c.unread, got)
		}
	}
}
