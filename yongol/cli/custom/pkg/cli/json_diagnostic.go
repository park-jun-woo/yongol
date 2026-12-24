//ff:type feature=cli type=model
//ff:what jsonDiagnostic — --json 출력의 진단 하나(소문자 키, 빈 값 생략)
package cli

// jsonDiagnostic is one element of the --json array.
type jsonDiagnostic struct {
	File        string   `json:"file"`
	Line        int      `json:"line"`
	Col         int      `json:"col"`
	Code        string   `json:"code"`
	Level       string   `json:"level"`
	Phase       string   `json:"phase,omitempty"`
	Message     string   `json:"message"`
	Advice      string   `json:"advice,omitempty"` // the diagnostic's Advice, or else its code's fix in codes.yaml
	Basis       []string `json:"basis,omitempty"`
	OperationID string   `json:"operationId,omitempty"`
}
