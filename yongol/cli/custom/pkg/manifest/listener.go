//ff:type feature=manifest type=model
//ff:what listener — manifest가 적은 리스너의 tls 블록 하나(키 경로, 블록, 그 서버를 여는 계약이 선언됐는지)
package manifest

// listener is one written tls block: its key path, the block (nil when the
// key holds null), the contract kind whose server it belongs to and
// whether that is declared.
type listener struct {
	Path   string
	TLS    *TLS
	Kind   string
	Opened bool
}
