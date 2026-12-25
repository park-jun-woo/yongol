//ff:func feature=cli type=util control=sequence
//ff:what fillAudit — 새로 만든 파일에 신뢰본을 쓰고 디스크에 내린 뒤 닫는다. 실패하면 파일을 0바이트로 비운다
package cli

import (
	"errors"
	"os"
)

func fillAudit(f *os.File, data []byte) error {
	err := f.Chmod(0o600)
	if err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	if err != nil {
		err = errors.Join(err, f.Truncate(0))
	}
	return errors.Join(err, f.Close())
}
