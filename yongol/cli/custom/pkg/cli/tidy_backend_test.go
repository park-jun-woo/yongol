//ff:func feature=cli type=test control=sequence
//ff:what tidyBackend — go 도구를 그 폴더에서 GOWORK=off로 부르고 출력을 stderr로 보낸다
package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTidyBackend(t *testing.T) {
	tool := filepath.Join(t.TempDir(), "go")
	os.WriteFile(tool, []byte("#!/bin/sh\necho \"$PWD $GOWORK $*\"\n"), 0o755)
	defer func(old string) { goTool = old }(goTool)
	goTool = tool
	dir := t.TempDir()
	var stderr bytes.Buffer
	if err := tidyBackend(dir, &stderr); err != nil || !strings.Contains(stderr.String(), dir+" off mod tidy") {
		t.Errorf("%v %q", err, stderr.String())
	}
}
