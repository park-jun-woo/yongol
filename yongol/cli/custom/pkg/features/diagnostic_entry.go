//ff:type feature=features type=model
//ff:what DiagnosticEntry — op 한 곳에서 선언하는 진단의 실행 메시지와 도움말
package features

// DiagnosticEntry describes one operation's check or guidance. The code
// identifies a TANGDOWN judgment for executable entries.
type DiagnosticEntry struct {
	Code         string            `yaml:"code"`
	Severity     string            `yaml:"severity"`
	Summary      string            `yaml:"summary"`
	Message      string            `yaml:"message,omitempty"`
	Languages    map[string]string `yaml:"languages,omitempty"`
	Explain      string            `yaml:"explain,omitempty"`
	Verification string            `yaml:"verification,omitempty"`
}
