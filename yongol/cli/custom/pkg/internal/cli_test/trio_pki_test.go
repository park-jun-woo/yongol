//ff:type feature=cli type=test-helper
//ff:what trioPKI — 시험이 만든 인증서: 서버 파일의 환경 변수와, 믿는 CA·다른 CA가 발급한 클라이언트 설정
package cli_test

import "crypto/tls"

// trioPKI holds the certificates of one test (newTrioPKI).
type trioPKI struct {
	env     []string    // the variables that name the server's files
	none    *tls.Config // trusts the server, shows no certificate
	good    *tls.Config // shows a certificate of the CA the server trusts
	foreign *tls.Config // shows a certificate of another CA
	old     *tls.Config // good, but at most TLS 1.2
}
