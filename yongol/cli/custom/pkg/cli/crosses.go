//ff:type feature=cli type=model
//ff:what crosses — SSOT 짝 교차 검사 패키지 (cs-st … mo-pg)을 explain·고치는 법이 SSOT처럼 찾도록 한 항목. SSOT 목록(ssots)에도 하위 명령에도 없다
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/cs-st"
	"github.com/park-jun-woo/yongol/pkg/ft-mf"
	"github.com/park-jun-woo/yongol/pkg/ft-oa"
	"github.com/park-jun-woo/yongol/pkg/ft-pg"
	"github.com/park-jun-woo/yongol/pkg/hu-oa"
	"github.com/park-jun-woo/yongol/pkg/mo-pg"
	"github.com/park-jun-woo/yongol/pkg/oa-pg"
	"github.com/park-jun-woo/yongol/pkg/oa-tg"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/pg-mf"
	"github.com/park-jun-woo/yongol/pkg/st-mf"
	"github.com/park-jun-woo/yongol/pkg/st-oa"
	"github.com/park-jun-woo/yongol/pkg/tg-mf"
	"github.com/park-jun-woo/yongol/pkg/tg-mo"
	"github.com/park-jun-woo/yongol/pkg/tg-pg"
)

// crosses lets `yongl explain` and the printed fixes find the codes of
// the cross check packages, which yongl check runs (checkCross), the way
// they find an SSOT's. They are not ssots: no PATH, grammar, check or
// subcommand of their own; a cross code's prefix is the four letters of
// its two SSOTs.
var crosses = []ssot{
	{Name: "oc-tg", Title: "OpenCLI ↔ TANGDOWN 교차 검사", Prefixes: []string{"OCTG"}, Codes: opencli.CodeInfos},
	{Name: "ft-oc", Title: "Features ↔ OpenCLI 교차 검사", Prefixes: []string{"FTOC"}, Codes: opencli.CodeInfos},
	{Name: "ft-aa", Title: "Features ↔ AsyncAPI 교차 검사", Prefixes: []string{"FTAA"}, Codes: asyncapi.CodeInfos},
	{Name: "aa-tg", Title: "AsyncAPI ↔ TANGDOWN 교차 검사", Prefixes: []string{"AATG"}, Codes: asyncapi.CodeInfos},
	{Name: "aa-mf", Title: "AsyncAPI ↔ Manifest 교차 검사", Prefixes: []string{"AAMF"}, Codes: asyncapi.CodeInfos},
	{Name: "cs-st", Title: "Style ↔ STML 교차 검사", Prefixes: []string{"CSST"}, Codes: csst.CodeInfos},
	{Name: "st-oa", Title: "STML ↔ OpenAPI 교차 검사", Prefixes: []string{"STOA"}, Codes: stoa.CodeInfos},
	{Name: "hu-oa", Title: "Hurl ↔ OpenAPI 교차 검사", Prefixes: []string{"HUOA"}, Codes: huoa.CodeInfos},
	{Name: "ft-oa", Title: "Features ↔ OpenAPI 교차 검사", Prefixes: []string{"FTOA"}, Codes: ftoa.CodeInfos},
	{Name: "ft-pg", Title: "Features ↔ DDL 교차 검사", Prefixes: []string{"FTPG"}, Codes: ftpg.CodeInfos},
	{Name: "ft-mf", Title: "Features ↔ Manifest 교차 검사", Prefixes: []string{"FTMF"}, Codes: ftmf.CodeInfos},
	{Name: "st-mf", Title: "STML ↔ Manifest 교차 검사", Prefixes: []string{"STMF"}, Codes: stmf.CodeInfos},
	{Name: "oa-tg", Title: "OpenAPI ↔ TANGDOWN 교차 검사", Prefixes: []string{"OATG"}, Codes: oatg.CodeInfos},
	{Name: "oa-mf", Title: "OpenAPI ↔ Manifest 교차 검사", Prefixes: []string{"OAMF"}, Codes: openapi.CodeInfos},
	{Name: "oa-pg", Title: "OpenAPI ↔ DDL 교차 검사", Prefixes: []string{"OAPG"}, Codes: oapg.CodeInfos},
	{Name: "tg-mo", Title: "TANGDOWN ↔ Models 교차 검사", Prefixes: []string{"TGMO"}, Codes: tgmo.CodeInfos},
	{Name: "tg-pg", Title: "TANGDOWN ↔ DDL 교차 검사", Prefixes: []string{"TGPG"}, Codes: tgpg.CodeInfos},
	{Name: "tg-mf", Title: "TANGDOWN ↔ Manifest 교차 검사", Prefixes: []string{"TGMF"}, Codes: tgmf.CodeInfos},
	{Name: "pg-mf", Title: "DDL ↔ Manifest 교차 검사", Prefixes: []string{"PGMF"}, Codes: pgmf.CodeInfos},
	{Name: "mo-pg", Title: "Models ↔ DDL 교차 검사", Prefixes: []string{"MOPG"}, Codes: mopg.CodeInfos},
}
