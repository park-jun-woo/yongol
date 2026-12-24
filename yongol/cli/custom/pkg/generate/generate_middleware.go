//ff:func feature=generate type=generator control=sequence
//ff:what generateMiddleware — internal/middleware: strict 형, 인증·app 역할(backend.auth), op별 요청 제한(backend.rate_limit), app 호스트 제한(<app>.domains), 필요한 것만
package generate

import (
	"path/filepath"
)

// generateMiddleware writes internal/middleware: strict.go (the
// oapi-codegen strict types every app's api package shares) when auth or
// rate limits are set, auth.go (JWT check, the current-claim, the app
// roles check) when auth is set, mfa.go (the token types) with two-factor
// login, rate_limit.go when rate limits are
// declared and host.go (the app host check, a gin middleware) when hosts
// says an app declares domains. auth and rate limits have the type of
// oapi-codegen strict middlewares; validateRequest runs them before the
// body is read.
func generateMiddleware(backend, module string, auth *authData, limits []rateData, hosts bool) error {
	dir := filepath.Join(backend, "internal", "middleware")
	if hosts {
		if err := renderTemplate("host.go.tmpl", filepath.Join(dir, "host.go"), nil); err != nil {
			return err
		}
	}
	if auth == nil && len(limits) == 0 {
		return nil
	}
	if err := renderTemplate("strict.go.tmpl", filepath.Join(dir, "strict.go"), nil); err != nil {
		return err
	}
	if auth != nil {
		if err := renderTemplate("auth.go.tmpl", filepath.Join(dir, "auth.go"), auth); err != nil {
			return err
		}
	}
	if auth != nil && auth.MFA != nil {
		if err := renderTemplate("mfa_auth.go.tmpl", filepath.Join(dir, "mfa.go"), auth); err != nil {
			return err
		}
	}
	if len(limits) == 0 {
		return nil
	}
	data := struct {
		Module     string
		RateLimits []rateData
	}{module, limits}
	return renderTemplate("rate_limit.go.tmpl", filepath.Join(dir, "rate_limit.go"), data)
}
