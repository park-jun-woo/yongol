//ff:func feature=orchestrator type=util control=selection
//ff:what presenceOf — 경로 하나의 SSOT 상태: 없음, 빈 폴더(선언만), 파일 또는 내용 있는 폴더
package yongol

import "os"

// presenceOf is the presence of the file or directory at path: absent
// when it does not exist, declared for an empty directory (or one that
// cannot be listed), populated for a file or a directory with entries.
func presenceOf(path string) SSOTPresence {
	info, err := os.Stat(path)
	switch {
	case err != nil:
		return SSOTAbsent
	case !info.IsDir():
		return SSOTPopulated
	}
	if entries, err := os.ReadDir(path); err == nil && len(entries) > 0 {
		return SSOTPopulated
	}
	return SSOTDeclared
}
