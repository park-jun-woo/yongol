//ff:type feature=schema type=model
//ff:what QueryCmd — sqlc 쿼리 결과 종류(:one, :many, :exec …)
package schema

// QueryCmd is the result kind of a sqlc query, written after its name
// (`-- name: GetUser :one`). The value is the word without the colon.
type QueryCmd string

// The result kinds sqlc accepts.
const (
	CmdOne        QueryCmd = "one"        // one row
	CmdMany       QueryCmd = "many"       // a slice of rows
	CmdExec       QueryCmd = "exec"       // error only
	CmdExecRows   QueryCmd = "execrows"   // affected row count
	CmdExecResult QueryCmd = "execresult" // driver result
	CmdExecLastID QueryCmd = "execlastid" // last insert id
	CmdCopyFrom   QueryCmd = "copyfrom"   // bulk insert
	CmdBatchExec  QueryCmd = "batchexec"  // batched :exec
	CmdBatchMany  QueryCmd = "batchmany"  // batched :many
	CmdBatchOne   QueryCmd = "batchone"   // batched :one
)
