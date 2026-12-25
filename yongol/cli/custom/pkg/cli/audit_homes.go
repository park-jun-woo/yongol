//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditHomes — 산출물에 남으면 안 되는 현재 사용자의 홈 경로들(HOME, 계정 정보, 링크를 푼 경로). 하나도 알 수 없으면 오류
package cli

import (
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

// auditHomes skips one-element homes such as / and /root: they name nobody
// and occur inside unrelated paths.
func auditHomes() ([]string, error) {
	var found []string
	if home, err := os.UserHomeDir(); err == nil {
		found = append(found, home)
	}
	if u, err := user.Current(); err == nil && u.HomeDir != "" {
		found = append(found, u.HomeDir)
	}
	if len(found) == 0 {
		return nil, errors.New("audit: cannot tell the home directory to look for")
	}
	var homes []string
	for _, home := range found {
		home = filepath.Clean(home)
		if strings.Count(filepath.ToSlash(home), "/") < 2 {
			continue
		}
		homes = append(homes, home)
		if real, err := realPath(home); err == nil && real != home {
			homes = append(homes, real)
		}
	}
	return homes, nil
}
