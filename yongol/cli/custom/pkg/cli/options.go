//ff:func feature=cli type=util control=sequence
//ff:what options — 검사에 필요한 출력 형식과 Tailwind 경로를 읽는다
package cli

import (
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func options(ctx tangine.Context, b tangine.Backing) (checkOptions, error) {
	q, err := tangine.OptArg[map[string]any](ctx, b, "query")
	if err != nil {
		return checkOptions{}, err
	}
	json, _ := q["json"].(bool)
	tw, found := q["tailwind"].(string)
	if !found {
		tw = os.Getenv(tailwindEnv)
	}
	return checkOptions{JSON: json, Tailwind: tw}, nil
}
