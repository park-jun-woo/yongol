//ff:func feature=generate type=generator control=sequence
//ff:what generateAPIKey — API 키의 발급 do(internal/apikey), 조회(internal/model/api_key.go), 요청 확인(internal/middleware/api_key.go)을 쓴다
package generate

import "path/filepath"

// generateAPIKey writes what manifest backend.auth.api_key adds:
// internal/apikey (the reference yongol/apikey, and the form and hash of a
// key), the lookup in internal/model and the check of a request in
// internal/middleware. Without a query a user package looks keys up and
// internal/model gets nothing. Without keys (nil) it writes nothing.
func generateAPIKey(backend string, d *apiKeyData) error {
	if d == nil {
		return nil
	}
	if err := renderTemplate("api_key.go.tmpl", filepath.Join(backend, "internal", "apikey", "apikey.go"), d); err != nil {
		return err
	}
	if d.Query != "" {
		if err := renderTemplate("api_key_model.go.tmpl", filepath.Join(backend, "internal", "model", "api_key.go"), d); err != nil {
			return err
		}
	}
	return renderTemplate("api_key_middleware.go.tmpl", filepath.Join(backend, "internal", "middleware", "api_key.go"), d)
}
