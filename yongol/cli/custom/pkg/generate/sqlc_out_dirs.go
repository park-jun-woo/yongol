//ff:func feature=generate type=parser control=iteration dimension=1
//ff:what sqlcOutDirs — DB 폴더의 사용자 sqlc.yaml이 정한 Go 출력 폴더들(그 DB 폴더 기준 절대 경로)
package generate

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// sqlcOutDirs reads <dbDir>/sqlc.yaml (version 2) of the database folder
// dbDir (specs/dbs/<name>) and returns the gen.go.out directory of every
// sql entry, resolved against dbDir.
func sqlcOutDirs(dbDir string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(dbDir, "sqlc.yaml"))
	if err != nil {
		return nil, err
	}
	var cfg struct {
		SQL []struct {
			Gen struct {
				Go struct {
					Out string `yaml:"out"`
				} `yaml:"go"`
			} `yaml:"gen"`
		} `yaml:"sql"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	var dirs []string
	for _, s := range cfg.SQL {
		dirs = append(dirs, filepath.Join(dbDir, s.Gen.Go.Out))
	}
	return dirs, nil
}
