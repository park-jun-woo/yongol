//ff:func feature=cli type=util control=iteration dimension=1
//ff:what paths — OpenCLI의 가변 길이 위치 인자를 문자열로 읽는다
package cli

import (
	"fmt"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func paths(ctx tangine.Context, b tangine.Backing) ([]string, error) {
	args, err := tangine.OptArg[[]any](ctx, b, "args")
	if err != nil {
		return nil, err
	}
	result := make([]string, len(args))
	for i, value := range args {
		str, ok := value.(string)
		if !ok {
			return nil, usageErr(CodeArguments, fmt.Sprintf("argument %d must be a string", i+1))
		}
		result[i] = str
	}
	return result, nil
}
