//ff:type feature=cli type=test-helper
//ff:what trioServer — 띄운 생성 서버: 프로세스, 두 리스너의 주소, 토큰
package cli_test

import (
	"bytes"
	"os/exec"
)

// trioServer is a running generated server (startTrio).
type trioServer struct {
	binary   string
	cmd      *exec.Cmd
	log      *bytes.Buffer // read it only after cmd.Wait
	http, ws string        // host:port
	secret   string        // signs the tokens
	member   string        // an access token with the role member
	visitor  string        // one with the role visitor
}
