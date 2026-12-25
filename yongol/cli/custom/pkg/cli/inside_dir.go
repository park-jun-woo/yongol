//ff:func feature=cli type=util control=iteration dimension=1
//ff:what insideDir — 있는 폴더가 다른 폴더 자신이거나 그 아래인지. OS가 푸는 실제 상위 폴더마다 파일 동일성으로 비교
package cli

import "os"

// insideDir compares file identity rather than spelling, so it also holds
// on a case-insensitive disk. It climbs by appending "/..", which the OS
// resolves after following links; filepath.Dir, Clean and Abs would drop a
// "link/.." by its spelling and arrive at another folder.
func insideDir(dir, outer string) (bool, error) {
	want, err := os.Stat(outer)
	if err != nil {
		return false, err
	}
	at, err := os.Stat(dir)
	if err != nil {
		return false, err
	}
	for !os.SameFile(at, want) {
		dir += "/.."
		parent, err := os.Stat(dir)
		if err != nil {
			return false, err
		}
		if os.SameFile(parent, at) {
			return false, nil
		}
		at = parent
	}
	return true, nil
}
