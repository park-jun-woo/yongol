//ff:type feature=tgmo type=model
//ff:what mfaQuery — yongol/mfa가 쓰는 모델 쿼리 하나(이름, 매개변수, 종류, 결과가 불인지)와 그 아홉 개
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// mfaQuery is a model query the generated package internal/mfa runs: its
// name, parameters and result (one row, or none for an :exec query). Bool
// says that the row must be one boolean.
type mfaQuery struct {
	Name   string
	Params []string
	Cmd    schema.QueryCmd
	Bool   bool
}

// mfaQueries are the model queries of yongol/mfa (manifest GRAMMAR.md,
// backend.auth.mfa, has their SQL). The package runs all of them, so a
// project that calls one of its dos needs every one.
var mfaQueries = []mfaQuery{
	{"MfaEnabled", []string{"user_id"}, schema.CmdOne, true},
	{"MfaStart", []string{"user_id", "secret_enc"}, schema.CmdOne, false},
	{"MfaPending", []string{"user_id", "setup_seconds"}, schema.CmdOne, false},
	{"MfaConfirm", []string{"user_id", "secret_enc", "step"}, schema.CmdOne, false},
	{"MfaAttempt", []string{"user_id", "max_attempts", "lockout_seconds"}, schema.CmdOne, false},
	{"MfaPass", []string{"user_id", "step"}, schema.CmdOne, false},
	{"MfaBackupReplace", []string{"user_id", "code_hashes"}, schema.CmdExec, false},
	{"MfaBackupUse", []string{"user_id", "code_hashes"}, schema.CmdOne, false},
	{"MfaRemove", []string{"user_id"}, schema.CmdExec, false},
}
