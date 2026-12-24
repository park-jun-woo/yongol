//ff:func feature=cli type=util control=iteration dimension=1
//ff:what InitProject — 프로젝트 경로에서 이름을 얻어 OpenCLI 명세를 새 디렉터리에 작성한다
package cli

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tangine/tangine/go/pkg/tangine"
)

var (
	//go:embed scaffold/yongol/manifest.yaml scaffold/yongol/cli/features.yaml scaffold/yongol/cli/api/opencli.yaml scaffold/yongol/cli/services/app/Run.md.tmpl
	scaffold    embed.FS
	projectName = regexp.MustCompile("^[a-z][a-z0-9_-]*$")
)

func InitProject(ctx tangine.Context, b tangine.Backing) error {
	args, err := paths(ctx, b)
	if err != nil {
		return err
	}
	if len(args) > 1 || (len(args) == 1 && args[0] == "") {
		return usageErr(CodeArguments, "yongl init [PROJECT_DIR]")
	}
	root, err := filepath.Abs(filepath.Join(args...))
	if err != nil {
		return err
	}
	name := filepath.Base(root)
	if !projectName.MatchString(name) {
		return usageErr(CodeArguments, "yongl init: project directory name must match "+projectName.String())
	}
	dir := filepath.Join(root, "yongol")
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return fmt.Errorf("yongl init: %w", err)
	}
	for _, file := range []string{"manifest.yaml", "cli/features.yaml", "cli/api/opencli.yaml", "cli/services/app/Run.md.tmpl"} {
		data, err := scaffold.ReadFile("scaffold/yongol/" + file)
		if err != nil {
			return err
		}
		out := filepath.Join(dir, strings.TrimSuffix(file, ".tmpl"))
		if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(out, []byte(strings.ReplaceAll(string(data), "{{name}}", name)), 0644); err != nil {
			return err
		}
	}
	fmt.Fprintln(os.Stdout, dir)
	return nil
}
