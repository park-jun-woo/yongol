//ff:func feature=cli type=util control=sequence
//ff:what RejectCheck — 이미 출력한 진단을 중복 출력하지 않고 실패를 알린다
package cli

import (
	"errors"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func RejectCheck(ctx tangine.Context, b tangine.Backing) error {
	return errors.New("")
}
