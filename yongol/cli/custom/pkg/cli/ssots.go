package cli

import (
	"github.com/park-jun-woo/stml"
	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// ssots are the eleven SSOTs in the order of pkg/README.md.
var ssots = []ssot{
	{
		Name: "features", Title: "<app>/features.yaml — app의 기능, op, 테이블 데이터·상태 전이",
		Path:     "manifest.yaml이 있는 폴더면 명세 폴더(app 폴더마다 manifest.yaml features가 지정한 파일·폴더를 app 폴더 기준으로, 없으면 <app>/features.yaml). 부모에 manifest.yaml이 있는 폴더는 app 폴더(그 app의 카탈로그). 그 밖의 폴더는 features 폴더(하위 폴더까지 .yaml을 모두 합친다. .yaml이 하나 이상, 모두 features 문법, .md만 무시하고 그 밖의 파일·manifest.yaml은 진단). 파일이면 features 파일 하나(이름·위치 자유, 확장자는 .yaml만). 카탈로그가 든 app 폴더(manifest.yaml이 있는 가장 가까운 위 폴더 specs 바로 아래 폴더)에 .yongol(승인 잠금)이 있으면 잠금도 대조한다",
		Prefixes: []string{"FT"}, Grammar: features.Grammar, Codes: features.CodeInfos, ReadCode: features.CodeRead, Check: checkFeatures,
	},
	{
		Name: "manifest", Title: "manifest.yaml — 인증, 역할, 보안, 인프라, app 블록",
		Path:     "manifest.yaml 파일, 또는 그것을 담은 명세 폴더",
		Prefixes: []string{"MF"}, Grammar: manifest.Grammar, Codes: manifest.CodeInfos, ReadCode: manifest.CodeRead, Check: checkManifest,
	},
	{
		Name: "hurl", Title: "<app>/tests/*.hurl — HTTP 시험",
		Path:     "폴더(하위 폴더까지 *.hurl 전부, 예: yongol/<app>/tests) 또는 .hurl 파일 하나",
		Prefixes: []string{"HU"}, Grammar: hurl.Grammar, Codes: hurl.CodeInfos, ReadCode: hurl.CodeRead, Check: checkHurl,
	},
	{
		Name: "style", Title: "<app>/style.css — Tailwind v4 부분집합(@theme 토큰, 컴포넌트 클래스)",
		Path:     "style.css 파일 하나, app 폴더(그 style.css, frontend/ 안의 읽히지 않는 시트도 찾는다), 또는 명세 폴더(app 폴더마다. manifest.yaml frontend.enabled: false면 아무것도 읽지 않는다)",
		Prefixes: []string{"CS"}, Tailwind: true, Grammar: style.Grammar, Codes: style.CodeInfos, ReadCode: style.CodeRead, Check: checkStyle,
	},
	{
		Name: "stml", Title: "<app>/frontend/ — 화면 배선(페이지·레이아웃 .html, sitemap.html, 컴포넌트 계약 components/*.yaml), github.com/park-jun-woo/stml",
		Path:     "프런트엔드 폴더(yongol/<app>/frontend/), 또는 그 안의 파일 하나(페이지 .html, layouts/·components/ 안의 파일은 그 위 폴더. 속한 폴더 전체를 읽고 그 파일의 진단만 보인다)",
		Prefixes: []string{"ST"}, Grammar: stml.Grammar, Codes: stmlCodeInfos, ReadCode: stml.CodeRead, Check: checkSTML,
	},
	{
		Name: "openapi", Title: "<app>/api/openapi.yaml — API 계약",
		Path:     "OpenAPI 파일, app 폴더(그 api/openapi.yaml), 또는 명세 폴더(app 폴더마다 api/openapi.yaml, 그리고 app끼리 operationId 중복 OAV-008)",
		Prefixes: []string{"OA"}, Grammar: openapi.Grammar, Codes: openapi.CodeInfos, ReadCode: openapi.CodeRead, Check: checkOpenAPI,
	},
	{
		Name: "opencli", Title: "<app>/api/opencli.yaml — CLI 계약",
		Path:     "OpenCLI 파일, app 폴더 또는 명세 폴더(각 app의 api/opencli.yaml)",
		Prefixes: []string{"OC"}, Grammar: opencli.Grammar, Codes: opencli.CodeInfos, ReadCode: opencli.CodeRead, Check: checkOpenCLI,
	},
	{
		Name: "asyncapi", Title: "<app>/api/asyncapi.yaml — 메시지 계약(WebSocket)",
		Path:     "AsyncAPI 파일, app 폴더 또는 명세 폴더(api/asyncapi.yaml이 있는 app마다, 그리고 app끼리 WebSocket 경로 중복 AAV-014)",
		Prefixes: []string{"AA"}, Grammar: asyncapi.Grammar, Codes: asyncapi.CodeInfos, ReadCode: asyncapi.CodeRead, Check: checkAsyncAPI,
	},
	{
		Name: "tangdown", Title: "<app>/services/**/*.md — 서비스 흐름, 권한, 상태 전이(TANGDOWN)",
		Path:     "services 폴더, 그것을 담은 app 폴더, 명세 폴더(services/가 있는 app 폴더마다), 또는 services 아래 .md 하나(services 전체를 읽고 그 파일의 진단만 보인다). 언어는 명세 폴더(app 폴더의 부모) manifest.yaml의 backend.tangdown(ko·en). 기본값은 없다: manifest가 없거나 못 읽으면 MFP-001, backend.tangdown가 없으면 MFV-060, ko·en이 아니면 YGP-004로 멈춘다",
		Prefixes: []string{"TG", "YG"}, Grammar: tangdown.Grammar, Codes: tangdown.CodeInfos, ReadCode: tangdown.CodeRead, Check: checkTangdown,
	},
	{
		Name: "ddl", Title: "dbs/<DB>/*.sql — 테이블, 열, 제약, 인덱스(PostgreSQL)",
		Path:     "manifest.yaml이 있는 명세 폴더(dbs/ 아래 DB 폴더 전부), DB 폴더(바로 아래 *.sql, 예: yongol/dbs/main), 또는 .sql 파일 하나",
		Prefixes: []string{"PG"}, Grammar: postgres.GrammarDDL, Codes: schema.CodeInfos, ReadCode: schema.CodeRead, Check: checkDDL,
	},
	{
		Name: "models", Title: "dbs/<DB>/models/<featureId>/*.sql — 모델의 sqlc 쿼리",
		Path:     "manifest.yaml이 있는 명세 폴더(DB 폴더마다 dbs/<DB>/models/, 쿼리 이름은 모든 DB를 통틀어 유일), models 폴더(예: yongol/dbs/main/models. <featureId>/*.sql만 읽는다. 바로 아래 .sql, feature 폴더 안 폴더, .sql·.md 아닌 파일은 진단), 또는 .sql 파일 하나(배치 검사 없이 그 파일만)",
		Prefixes: []string{"MO"}, Grammar: postgres.GrammarModels, Codes: schema.CodeInfos, ReadCode: schema.CodeQueryRead, Check: checkModels,
	},
}
