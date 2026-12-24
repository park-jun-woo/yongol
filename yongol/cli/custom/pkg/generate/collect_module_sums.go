//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what collectModuleSums — 사용자 모듈의 체크섬을 모아 서로 다른 값은 거부한다
package generate

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

func collectModuleSums(file string, sums map[string]string) error {
	st, err := os.Lstat(file)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("invalid checksum file %s", file)
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 3 || !strings.HasPrefix(f[2], "h1:") {
			return fmt.Errorf("invalid checksum in %s", file)
		}
		h, err := base64.StdEncoding.DecodeString(f[2][3:])
		if err != nil || len(h) != 32 {
			return fmt.Errorf("invalid checksum in %s", file)
		}
		key := f[0] + " " + f[1]
		if prev := sums[key]; prev != "" && prev != f[2] {
			return fmt.Errorf("conflicting checksums for %s", key)
		}
		sums[key] = f[2]
	}
	return nil
}
