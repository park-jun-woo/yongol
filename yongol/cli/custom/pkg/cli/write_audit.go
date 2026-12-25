//ff:func feature=cli type=util control=sequence
//ff:what writeAudit — SPECS·ROOT 밖의 기존 폴더에 신뢰본을 새 파일(0600)로만 쓴다. 이미 있는 파일·링크는 건드리지 않고, 쓰다 실패하면 내용을 비운다
package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// writeAudit never removes anything: after a failed write an empty file
// stays at out, which no reader can take for an audit.
func writeAudit(specs, root, out string, data []byte) error {
	if len(data) == 0 {
		return errors.New("audit: no data to write")
	}
	dir, name := filepath.Split(out)
	if name == "" || name == "." || name == ".." {
		return fmt.Errorf("audit output %q is not a file path", out)
	}
	// dir stays as spelled: Clean would turn "link/.." into another folder
	// than the one the OS opens.
	if dir == "" {
		dir = "."
	}
	if err := checkAuditLocation(specs, root, dir); err != nil {
		return err
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer r.Close()
	// O_EXCL refuses an existing name, a dangling link included.
	f, err := r.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	return fillAudit(f, data)
}
