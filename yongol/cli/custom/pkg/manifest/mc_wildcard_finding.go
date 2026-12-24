//ff:func feature=manifest type=helper control=iteration dimension=1
//ff:what mcWildcardFinding — cors 하나가 allow_credentials와 와일드카드 origin을 함께 가졌는지 본다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mcWildcardFinding returns a finding when c allows credentials together
// with the "*" origin. base is the cors block path.
func mcWildcardFinding(base string, c *CORS) []Finding {
	if c == nil {
		return nil
	}
	for _, o := range c.AllowOrigins {
		if manifestCase(policy.CheckingMFV036, map[string]any{"origin": o, "credentials": c.AllowCredentials}) {
			return []Finding{{Path: base + ".allow_origins", Message: "allow_origins \"*\" cannot be combined with allow_credentials: true; list explicit origins"}}
		}
	}
	return nil
}
