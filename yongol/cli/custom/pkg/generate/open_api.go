//ff:func feature=generate type=generator control=sequence
//ff:what OpenAPI — 레거시처럼 PATH의 oapi-codegen CLI로 OpenAPI 파일 하나에서 types·strict-server·gin 코드를 outDir/server.gen.go에 쓴다
package generate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// OpenAPI runs the oapi-codegen CLI found on PATH, as the legacy yongol
// generate did (pkg/generate/gogin/generate_openapi_gogin.go): package
// pkg, -generate types,strict-server,gin,spec, output outDir/server.gen.go.
// OpenAPI 3.1 needs oapi-codegen v2.9.0 or later (v2.6.0 rejects
// `type: [T, "null"]`). Where outDir is in arts/backend is not decided
// yet (the legacy internal/api is user code now), so the caller gives it.
// v2.9.0 binds a string of contentMediaType text/html as a base64 file;
// htmlSpec has it bound as a string.
func OpenAPI(specPath, outDir, pkg string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", outDir, err)
	}
	spec, err := htmlSpec(specPath)
	if err != nil {
		return fmt.Errorf("openapi: %w", err)
	}
	cmd := exec.Command("oapi-codegen", "-package", pkg, "-generate", "types,strict-server,gin,spec", "-o", filepath.Join(outDir, "server.gen.go"), spec)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("oapi-codegen: %w — %s", err, out)
	}
	return nil
}
