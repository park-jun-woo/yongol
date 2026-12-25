//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditHash — 파일 하나를 조각으로 읽으며 SHA-256(소문자 16진)을 구하고 유출을 검사. 목록의 파일과 다르거나 크기가 바뀌면 오류
package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"
)

// auditHash keeps the last auditOverlap bytes of each window in front of the
// next one, so a leak across two reads is still found whole.
func auditHash(r *os.Root, name string, want fs.FileInfo, homes []string) (string, error) {
	const auditOverlap = 8 << 10
	// O_NONBLOCK: a file swapped for a pipe must fail, not hang.
	f, err := r.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	got, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !sameInfo(want, got) {
		return "", fmt.Errorf("audit: %q changed while it was read", name)
	}
	sum := sha256.New()
	// One byte past the listed size is enough to notice a growing file.
	in := io.TeeReader(io.LimitReader(f, want.Size()+1), sum)
	buf := make([]byte, auditOverlap+64<<10)
	kept, size := 0, int64(0)
	for {
		n, err := in.Read(buf[kept:])
		size += int64(n)
		window := buf[:kept+n]
		if leak := auditLeak(window, homes); leak != nil {
			return "", fmt.Errorf("audit: %q %w", name, leak)
		}
		kept = copy(buf, window[max(0, len(window)-auditOverlap):])
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}
	if size != want.Size() {
		return "", fmt.Errorf("audit: %q changed while it was read", name)
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}
