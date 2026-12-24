//ff:func feature=features type=parser control=selection
//ff:what ParseLockFile — .yongol을 읽는다. 없으면 (nil, nil): 아직 승인한 것이 없다
package features

import (
	"errors"
	"io/fs"
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseLockFile reads and parses the lock file at path. A missing file is
// not an error: it returns a nil Lock, which VerifyLock reads as "nothing
// approved yet". Any other read failure is FTP-001.
func ParseLockFile(path string) (*Lock, []diagnostic.Diagnostic) {
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: err.Error()}}
	}
	return ParseLock(path, data)
}
