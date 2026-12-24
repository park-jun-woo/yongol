//ff:func feature=orchestrator type=util control=sequence
//ff:what bindExternal — 명세의 Go 모듈에서 외부 공개 패키지를 찾아 생성 백엔드에 동일한 소스 경로를 연결한다
package yongol

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func (fs *Fullstack) bindExternal(dir, pkg string) error {
	if strings.Contains("/"+pkg+"/", "/internal/") || strings.ContainsAny(pkg, "@\\") || strings.Contains(pkg, "...") || strings.HasPrefix(pkg, "-") {
		return fmt.Errorf("expected a public Go package, got %q", pkg)
	}
	// Resolve only the requested package, without walking dependencies or changing go.mod.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "list", "-find", "-mod=readonly", "-json=Module", pkg)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "GOPROXY=off", "GONOPROXY=none", "GOVCS=*:off", "GOFLAGS=", "GOTOOLCHAIN="+runtime.Version())
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return fmt.Errorf("external module lookup: %w", ctx.Err())
	}
	if err != nil {
		return fmt.Errorf("cannot resolve external package %s from %s (check go.mod): %w", pkg, dir, err)
	}
	var info struct{ Module struct{ Path, Dir string } }
	if err := json.Unmarshal(data, &info); err != nil {
		return err
	}
	mod := info.Module
	if mod.Path == "" || mod.Dir == "" || (fs.HostModules[mod.Path] != "" && fs.HostModules[mod.Path] != mod.Dir) {
		return fmt.Errorf("missing or conflicting Go module for %s", pkg)
	}
	fs.HostModules[mod.Path] = mod.Dir
	return nil
}
