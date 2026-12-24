//ff:func feature=generate type=parser control=iteration dimension=1
//ff:what sqlcEntries — DB 폴더의 사용자 sqlc.yaml에서 sql 항목마다 schema·queries 경로와 gen.go.sql_package를 읽는다
package generate

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// sqlcEntries reads <dbDir>/sqlc.yaml (version 2) of the database folder
// dbDir (specs/dbs/<name>) and returns what Check looks at of every sql
// entry.
func sqlcEntries(dbDir string) ([]sqlcEntry, error) {
	data, err := os.ReadFile(filepath.Join(dbDir, "sqlc.yaml"))
	if err != nil {
		return nil, err
	}
	var cfg struct {
		SQL []struct {
			Schema  yaml.Node `yaml:"schema"`
			Queries yaml.Node `yaml:"queries"`
			Gen     struct {
				Go struct {
					SQLPackage string `yaml:"sql_package"`
				} `yaml:"go"`
			} `yaml:"gen"`
		} `yaml:"sql"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	var out []sqlcEntry
	for _, s := range cfg.SQL {
		out = append(out, sqlcEntry{Schema: yamlStrings(s.Schema), Queries: yamlStrings(s.Queries), SQLPackage: s.Gen.Go.SQLPackage})
	}
	return out, nil
}
