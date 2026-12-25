//ff:func feature=cli type=util control=sequence
//ff:what auditPath — 비정상 경로(UTF-8 아님·역슬래시·비인쇄 문자), 이름으로 분명한 비밀 파일, 개인 홈 경로를 거부. 경로 원문은 메시지에 싣지 않는다
package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"unicode"
)

// secretName matches the lower-case names that only credentials carry. A
// .pem file may be a public certificate, so auditLeak judges its content.
var secretName = regexp.MustCompile(`^(\.env(\..+)?|\.pgpass|[._]netrc|\.git-credentials|\.htpasswd|\.ssh|\.gnupg|\.aws|\.secrets|id_(rsa|dsa|ecdsa|ed25519)(_sk)?|.*\.(key|p12|pfx|jks|keystore|kdbx))$`)

// secretSample matches the committed templates of .env, which hold no values.
var secretSample = regexp.MustCompile(`^\.env\.(example|sample|template)$`)

// homeEntry matches an entry below a personal home that was copied into ROOT
// with its full path. It is anchored: web/home/a/b is an ordinary asset.
var homeEntry = regexp.MustCompile(`^(home/[^/]+|Users/[^/]+|mnt/c/Users/[^/]+|root)/`)

// auditPath judges the last element of name; the walk has already judged
// its parents. Its errors leave name out: the name itself may be the leak, or
// may reorder the text of a terminal.
func auditPath(name string, homes []string) error {
	if !fs.ValidPath(name) || strings.Contains(name, `\`) || strings.ContainsFunc(name, func(c rune) bool { return !unicode.IsPrint(c) }) {
		return errors.New("audit: ROOT holds an abnormal path")
	}
	base := strings.ToLower(path.Base(name))
	if secretName.MatchString(base) && !secretSample.MatchString(base) {
		return errors.New("audit: ROOT holds a secret file")
	}
	if homeEntry.MatchString(name) {
		return errors.New("audit: a path in ROOT is a personal home path")
	}
	if err := auditLeak([]byte("/"+name), homes); err != nil {
		return fmt.Errorf("audit: a path in ROOT %w", err)
	}
	return nil
}
