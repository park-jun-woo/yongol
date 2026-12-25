# manifest 규칙 목록 (설계 문서)

이 문서는 manifest 단독 규칙의 설계(불변식, 판정 경로, 면제·우선순위, 근거, 레거시 처분)다. 구현(`rules.go`의 규칙 표: 코드 상수와 탐지 함수, `codes.yaml`의 규칙 메타, 그래프)은 이 설계를 따른다.
진단 코드 목록(요약, 옛 코드·레거시 ID, 설명, 예, 고치는 법)의 SSOT는 `codes.yaml`이다. `yongl manifest codes`, `yongl explain <코드>`로 본다. 상수 `codes_gen.go`는 그 파일에서 `diagnostic.GenerateCodes`로 만든다.
레거시 규칙(C-*, SEC-*, OBS-*, CORS-01, XDN-01/05/07)은 재료로만 썼다. 교차 규칙(OpenAPI·DDL·Rego·SSaC와 맞대는 것)은 여기 없다.

## 주장과 불변식

**주장(claim)**: "이 manifest로 만든 생성물은 빌드되고, 선언한 대로 동작한다."

주장은 아래 불변식(warrant)이 모두 설 때 선다. 규칙은 불변식에 대한 **반박(counter)** 이다.

| 불변식 | 내용 |
|---|---|
| I-DOC | 문서가 `yongol/v1` `Project` 문서이고 생성 대상(백엔드 모듈·언어), TANGDOWN 문서의 표면 언어(`backend.tangdown`), 브랜드 자산(표시 이름, 로고, 브랜드 이미지 폴더)과 features 카탈로그 위치를 정한다. 프런트엔드가 켜졌으면 로고가 있고, 브랜드 이미지 파일은 이름이 정한 형식·크기다 |
| I-AUTH | 인증 경계가 선다: jwt면 서명 키는 환경 변수이고 사용자 테이블과 클레임이 생성 가능한 꼴이다. tongmun이면 토큰 설정이 없다 |
| I-TOKEN | 토큰 종류(access / refresh / mfa_pending / mfa_setup)마다 수명이 서버가 읽을 수 있는 값이다 |
| I-CSRF | 쿠키로 인증되는 전송 방식에는 CSRF 방어가 있다 |
| I-ABUSE | 인증 끝점에 무차별 대입 방어(rate limit)가 실제로 걸린다 |
| I-MFA | 2단계 인증이 켜지면 그 흐름이 설 수 있다(키, 수명, 역할, 클레임) |
| I-HTTP | 서버가 선언한 포트·크기 한도·신뢰 프록시로 뜬다 |
| I-ORIGIN | 교차 출처 정책이 브라우저에서 받아들여진다 |
| I-HEADER | 보안 헤더 값이 생성기가 아는 값이다 |
| I-OBS | 관측(메트릭·트레이싱) 설정이 SDK가 받아들이는 값이다 |
| I-STORE | 내장 백엔드(session/cache/queue/file)가 구현된 것이다 |
| I-APP | 폴더가 app이다: app마다 `yongol/<app>/` 폴더가 있고 이름이 app 이름일 수 있으며, app 블록은 그 폴더를 덮어쓰고, app들은 한 백엔드에서 겹치지 않는 조각이다(경로 접두사, 호스트 이름) |
| I-FRONT | 프런트엔드를 만들지가 `frontend.enabled`로 명시되고, 켜져 있으면 생성기가 아는 대상(`lang`·`framework`)이 적혀 있다 |

## 수준

- **check**: 생성물이 빌드되지 않거나, 선언과 다르게 동작한다(조용히 기본값으로 떨어지는 것 포함). 생성을 막는다.
- **lint**: 권고. 생성을 막지 않는다.

파싱 진단(MFP-*)은 모두 check다. 파싱이 실패하면 규칙은 돌지 않는다.

## TANGDOWN 판정과 진단 경로

활성 검사 85개의 사안은 용골 저장소의 `yongol/cli/services/manifest/` 아래에 둔다. `ManifestRelations.md`가 9개 면제 사유와 24개 면제 간선, 8개 우선순위 간선을 정한다. `MFV055.md`는 `MFV-054`의 경로 판정을 재사용하고, `BrandReadable` 사안으로 이미지 읽기 여부도 정한다. 예를 들어 `MFV-022`는 `MFV022.md`에서 CSRF가 명시적으로 꺼졌는지 판정한다. Go는 원문과 기본값을 반영한 설정에서 관측값을 가져와 생성된 사안에 넘기고 진단 위치와 메시지를 붙인다. 유효성을 질문하는 사안은 음수일 때 진단한다. 나머지는 양수일 때 진단한다.

`yongol/cli/custom/`에서 다음 명령으로 갱신한다.

```sh
tangdown check md ../services/manifest
tangdown gen ../services/manifest -t go -o pkg/manifest/internal/manifest
go test ./pkg/manifest/...
```

아래의 단순·그래프 구분은 사안 판정 이후의 진단 처리 방식이다.

- **단순**: 규칙 간 면제·우선순위 처리가 없으면 사안에서 얻은 발견을 그대로 진단한다.
- **그래프**: 아래 셋 중 하나라도 있으면 그래프다.
  1. **면제(except)**: 전역 조건이 반박을 꺾는다. 여러 규칙이 같은 조건 노드를 공유한다(X-MFA-OFF를 MFV-028..032·MFL-009..010이, X-NO-COOKIE를 MFV-022·MFL-004가, X-FRONT-OFF를 MFV-019·MFV-020·MFV-052가).
  2. **연쇄 억제(supersedes)**: 근본 원인 규칙이 서면 그 그림자 규칙을 가려 근본 원인 하나만 진단한다.
  3. **프로젝트 면제(waiver)**: lint 규칙은 `Options.Waive`(규칙 ID → 사유)로 끌 수 있다. 면제 목록은 데이터 예외 노드(`waived`)로 들어간다. check 규칙에는 이 노드가 없어 면제할 수 없다.

  탐지 함수의 발견은 반박(counter) 노드의 근거가 되고, 진단은 그래프 판정(trace)에서 이겨 남은 반박에서만 나온다. 꺾인 반박은 `Report.Suppressed`에 무엇이 꺾었는지(`except X-…`, `waiver: 사유`, `superseded`)와 함께 남는다. 진단의 `Basis`에는 성립하지 않은 면제(`except X-PROXY does not hold`)와 `not waived`가 적힌다.

  그래프 구조: 주장 하나(이 문서) → 불변식 warrant 노드(불변식×수준마다 하나, 언제나 선다) ← 반박 counter 노드(규칙마다 하나, 발견이 있으면 선다, check는 Fail·lint는 Review) ← except 노드(조건마다 하나, 공유) / waiver 노드(lint 규칙마다 하나). supersedes 간선은 counter 사이에 놓인다. 탐지 함수 안에는 면제 if가 없다.

  사실(`Facts`: 규칙별 발견, 조건, 면제 목록)은 `collectFacts` 한 곳에서 미리 계산하고, 노드 함수는 그것만 읽는다.

두 경로 모두 같은 진단(파일:줄:열, 규칙 ID, check/lint, 메시지)을 낸다.

## 면제 조건(except 노드)

| 조건 | 참일 때 |
|---|---|
| X-NO-COOKIE | 어떤 전송 방식(백엔드 `auth.mode`의 실효값, app 블록 `auth_mode`의 실효값)도 쿠키(`cookie`/`hybrid`)를 쓰지 않는다 |
| X-COOKIE | 어떤 전송 방식이 쿠키를 쓴다 |
| X-OPENCLI | `backend.controller`에 `openapi`가 없으면(`opencli` 하나) HTTP 인증과 Login 요청 제한의 의무를 면제한다(MFV-006, MFV-023, MFV-024) |
| X-PROXY | `backend.http.trusted_proxies`가 하나 이상 선언됐다 |
| X-MFA-OFF | `backend.auth.mfa` 블록이 없거나 `enabled: false`다 |
| X-CORS-OFF | `backend.cors.enabled`가 `true`가 아니다(생성기가 CORS 미들웨어를 내지 않는다) |
| X-TRACE-OFF | `backend.observability.tracing.enabled`가 `true`가 아니다 |
| X-FRONT-OFF | `frontend.enabled: false`이거나, 선언한 계약에 `opencli`가 있거나 `openapi`가 없다. `lang`·`framework`가 비었거나 `enabled`·블록이 없다고 꺼진 것으로 보지 않는다(`enabled` 없음은 MFV-058) |
| X-TONGMUN | `backend.auth.type`이 `tongmun`이다. 토큰과 로그인이 없으므로 사용자 테이블, 클레임, 요청 제한의 의무를 면제한다(MFV-011, MFV-012, MFV-023, MFV-024) |

## 우선순위(supersedes)

| 앞선 규칙 | 가리는 규칙 | 이유 |
|---|---|---|
| MFV-006 | MFV-023 | 인증 블록이 없으면 "인증에 rate_limit이 없다"는 같은 결함의 그림자다 |
| MFV-023 | MFV-024 | rate_limit이 통째로 없으면 Login 항목 누락은 따로 말할 필요가 없다 |
| MFV-010 | MFV-022, MFL-007, MFL-004 | 모르는 `auth.mode`면 쿠키를 쓰는지 정할 수 없어 쿠키 판정이 무의미하다 |
| MFV-046 | MFV-022, MFL-007, MFL-004 | app `auth_mode`가 모르는 값이면 같다 |

설계 초안에 있던 MFV-022 → MFL-007 간선은 뺐다. MFL-007은 X-COOKIE로, MFV-022는 X-NO-COOKIE로 꺾이므로 둘은 동시에 서지 않는다. 그래프로 옮겨 보니 그 간선이 면제와 겹치는 중복이었다.

## 규칙 표

`codes.yaml`은 불변식, 경로 이유와 근거를 정의하고, 독자를 위해 TANGDOWN의 면제와 우선순위를 `except`와 `supersedes`에 기록한다. `TestRuleMeta`가 실제 간선과 대조한다. `rules.go`에서 코드와 탐지 함수를 연결하고, `withCodeMeta`는 규칙 표를 초기화할 때 `ManifestExemption`과 `ManifestPriority`로 각 간선을 판정한다. `ManifestPrioritySource`는 앞설 수 있는 규칙을 추려 모든 규칙 쌍을 순회하는 비용을 줄인다. 그래프 경로는 면제, 우선순위 참여, lint 여부로 유도한다.

ID는 `MF<P|V|L>-<세 자리 번호>`다(MF = manifest). 글자는 수준을 따른다: `P` 파싱(check), `V` 검증(check), `L` 린트(lint). 번호는 글자마다 001부터 규칙 표(`rules.go`) 순서대로 빈칸 없이 매긴다. 범주(불변식)는 ID에 들어가지 않고 아래 범주 표와 `codes.yaml`의 `invariant`로 읽는다.
레거시 규칙 ID와 2026-12-04 이전 yongol 코드(`MF-A01` …)는 `codes.yaml`의 `legacy`에 적는다(예: `MF-A01, C-6`). 수준은 코드 글자에서 나오므로(`rule.level`) 규칙 표에 따로 적지 않는다.

| 범주 | 불변식 | 옛 그룹 | 코드 |
|---|---|---|---|
| 문서·대상 | I-DOC | `MF-H` | MFV-001..005, MFV-053..055, MFV-057, MFV-060..065, MFV-075, MFL-015 |
| 인증 | I-AUTH | `MF-A` | MFV-006..020, MFV-071..073, MFV-084..086, MFL-001, MFL-004 (MFL-002..003 은퇴) |
| 토큰 | I-TOKEN | `MF-T` | MFV-021, MFL-005..006 |
| CSRF | I-CSRF | `MF-S` | MFV-022, MFL-007 |
| rate limit | I-ABUSE | `MF-R` | MFV-023..027, MFL-008 |
| MFA(2단계 인증) | I-MFA | `MF-M` | MFV-028..032, MFL-009..010 |
| HTTP 서버 | I-HTTP | `MF-X` | MFV-033..035, MFV-078..080 |
| CORS | I-ORIGIN | `MF-C` | MFV-036..037, MFL-011 |
| 보안 헤더 | I-HEADER | `MF-SH` | MFV-038..039, MFL-012..013 |
| 관측 | I-OBS | `MF-O` | MFV-040..043 |
| 내장 백엔드 | I-STORE | `MF-B` | MFV-044, MFL-014 |
| app | I-APP | `MF-D` | MFV-045..047, MFV-066..070, MFV-074, MFV-077, MFV-087 |
| 데이터베이스 | (없앰) | `MF-DB` | 없음 (MFV-048..051 은퇴: DB는 manifest가 아니라 `dbs/<이름>/` 폴더) |
| 프런트엔드 | I-FRONT | `MF-FE` | MFV-052, MFV-058..059, MFV-076(OpenCLI 프런트엔드 지원 전까지 임시 제한) |
| 파싱 진단 | — | `MF-P` | MFP-001..008 |

레거시 `MFA-03`(계획)은 옛 ID일 뿐 이 체계가 아니다.

### 통문 인증 (MFV-007)

- 새 코드를 만들지 않고 MFV-007이 세 가지를 본다: 모르는 `type`, `tongmun`이 받지 않는 계약(사안 `TongmunContracts`), `tongmun`에 적은 JWT 전용 옵션(사안 `TongmunOption`).
- 옵션은 키가 적혔는지로 본다(`tongmunOptions`). 값이 비었거나 `enabled: false`여도 적은 것이다.
- operation의 헤더와 `security`는 OpenAPI 교차 검사가 본다(OAMFV-001).

### 여러 계약 (MFV-005, 075..080)

- `asyncapi`는 혼자 선언해도 복합이다(`Effective.Mixed`). 계약이 하나인 옛 방식의 path 읽기와 생성물에 셋째 방식을 더하지 않으려는 것이다.
- MFV-078..080은 리스너의 표(`listeners`) 하나를 읽는다. `client_ca_env`나 `tls`를 빈 값으로 적은 것은 안 적은 것과 다르게 본다(`input.written`): 조용히 상호 TLS나 TLS가 꺼지지 않게 한다. MFV-079는 MFV-009의 사안을 함께 쓰고, 붙여 넣은 개인 키일 수 있어 값을 메시지에 싣지 않는다.
- `backend.controller`는 문자열 또는 목록이다. 같은 뜻을 두 꼴로 적지 않도록 하나짜리 목록은 받지 않는다. 파서는 `list` 태그가 붙은 키만 두 꼴을 받고(`decoder.listed`), 그 밖의 형은 전처럼 MFP-004다.
- MFV-075가 거절한 목록은 아는 이름만 남겨 읽는다. 하나만 남으면 계약 하나인 프로젝트로 보아, 원인 하나에 진단이 줄지어 나오지 않는다.
- MFV-077은 `Options.Dir`를 알 때만, 복합이고 `extends`가 없을 때만 본다. 계약이 하나인 프로젝트는 전의 규칙 그대로다(OCP-001, OpenAPI는 없어도 된다).
- MFV-045: 복합에서 OpenAPI 계약이 없는 app은 라우트가 없어 접두사 비교에서 뺀다.

### app — 폴더가 app이다 (`domains` 블록 없앰)

사용자 결정(2026-12-12): app은 `yongol/<app>/` 폴더이고, app이 하나여도 폴더다. 공용은 specs 루트의 `manifest.yaml`·`dbs/`·`internal/`, app 몫은 `<app>/features.yaml`·`api/openapi.yaml`(OpenCLI는 `api/opencli.yaml`, AsyncAPI는 `api/asyncapi.yaml`)·`services/`·`frontend/`·`style.css`·`tests/`(고정 위치, 공용 시트 없음). 예전 이름은 "도메인"이었고 불변식 I-DOMAIN을 I-APP으로 바꿨다.

- features 카탈로그도 app마다다(사용자 정정 2026-12-12). `features` 키는 각 app 폴더 기준 경로이고(MFV-057), 교차 검사는 같은 app 안의 문서끼리 대조한다. `tables`는 지금 문법 그대로 각 app의 features 안에 둔다. app이 둘 이상이면 같은 테이블을 app마다 다시 선언해야 하는 문제는 미결이다. 역할은 manifest 루트 `roles`로 옮겼다(아래 "역할 어휘").

- manifest의 `domains:` 블록(`openapi`·`frontend`·`style` 경로)과 `frontend.style`을 없앴다. 쓰면 MFP-003(안내 붙음, `retiredKeys`). 경로를 manifest가 적지 않으므로 그 경로를 보던 규칙(도메인 하나, openapi 없음, frontend 없음, 루트 frontend 공유, openapi 공유, 시트 경로)도 함께 없앴다(코드에서 지웠고 그 번호는 다른 규칙이 이어 쓴다).
- 루트 키 중 소문자 kebab 이름이고 값이 맵(또는 빈 값)인 모르는 키가 app 블록(`Manifest.Apps`)이다. 키는 `route_prefix`, `auth_mode`, `cors`, `domains`(이 app이 응답하는 호스트 이름 목록), `roles`(이 app에 들어올 수 있는 역할, MFV-074). 블록이 없는 app 폴더는 루트 값을 물려받는다(`Effective.App`).
- 새 배치 규칙(폴더를 읽는 것은 `Options.Dir`가 있을 때만): MFV-066(폴더 없는 블록), MFV-067(app 이름이 될 수 없는 폴더·블록: kebab 아님, manifest 루트 키, `dbs`·`internal`), MFV-068(specs 루트에 남은 단일 사이트 항목, `features.yaml` 포함). 새 값 규칙: MFV-069(`domains` 빈 목록·호스트 이름 꼴 아님), MFV-070(같은 호스트 이름 두 번, app 안이나 app끼리).
- MFV-045는 폴더를 알면 블록 없는 app 폴더도 빈 접두사로 넣어 비교한다.
- app끼리 operationId가 겹치면 안 된다는 규칙은 manifest 단독이 아니라 OpenAPI 교차 판정이라 `pkg/openapi`(OAV-008)가 맡는다.
- 생성기는 app마다 `route_prefix` 라우트 그룹을 만들고 `domains`를 적은 app은 Host로 가른다(아니면 404). `roles`를 적은 app은 인증된 요청의 역할(`role_claim`, 여럿이면 하나만 맞아도 된다)이 목록에 없으면 403이다. guest op는 영향이 없다. 로그인 때 역할이 맞지 않는 토큰을 거절하는 것은 제안일 뿐 하지 않는다. app별 `auth_mode`·`cors`는 아직 생성에 쓰지 않는다(백엔드 값 하나). `domains`로 CORS `allow_origins`를 만들지 않는다.

### 데이터베이스 — 은퇴 (`backend.databases` 없앰)

DB는 manifest에 선언하지 않는다. specs `dbs/` 아래 폴더 하나가 DB 하나이고 폴더 이름이 DB 이름이다(사용자 결정). 방언은 PostgreSQL 하나뿐이라 DB별로 manifest에 남길 결정이 없어 `backend.databases`를 통째로 없앴고, 쓰면 MFP-003(안내 붙음)이다. 불변식 I-DB도 없앴다. DB 배치(폴더, 쿼리 이름 유일, 생성은 DB 하나)는 DDL·Models 코드(`schema/codes.yaml`: PGP-001, MOV-001, PGV-006)가 맡는다.

## 역할 어휘

사용자 결정(2026-12-12): 역할 어휘는 manifest 루트 `roles:`(항목 `id`·`desc`)에서 선언하고 모든 app이 함께 쓴다. 2026-12-04부터는 features 카탈로그 최상위 `roles:`에 있었으나, features가 app마다 나뉘면서 app마다 같은 역할을 다시 선언하게 되어 루트로 옮겼다. 역할은 사용자가 승인하는 사업 결정이라 키를 빼는 기본값이 없다. 예약 역할 `guest`(로그인하지 않은 사용자)·`signed`(로그인한 모든 사용자, admin 포함)·`admin`(시스템 최고 관리자, 명시된 곳에서만 허용)은 선언하지 않아도 늘 있고, 선언은 설명을 붙이는 선택이다(뜻은 그대로).

- features 쪽 역할 규칙(옛 FTV-024 키 없음, FTV-025 id 꼴, FTV-026 중복)은 manifest 규칙 MFV-071(키 없음), MFV-072(id 꼴·빈 desc), MFV-073(중복)이 되었다. features 카탈로그의 `roles` 키는 이제 features 쪽 모르는 키다.
- MFV-031은 역할이 선언됐는지까지 본다(루트 `roles`의 id이거나 `signed`·`admin`). 예약어와 꼴(`"*"` → `signed` 안내, `guest` 금지, snake_case)도 그대로 본다.
- `<app>.roles`(MFV-074): 루트 `roles`의 id나 예약 역할만, 빈 목록·중복 없이. 안 쓰면 제한 없음. `guest`를 적어도 막지 않는다(생성기는 인증된 요청의 역할만 보므로 뜻이 없다, 미결).
- `<app>.mobile`(MFV-087)을 쓰면 대상, 애플리케이션 식별자, HTTPS 기준 주소가 모두 있어야 한다. `md16Mobile`은 대상 중복과 미지원 대상, 예약어를 포함하는 잘못된 식별자, 인증 정보나 경로를 넣은 주소를 거절한다. 생략하면 검사와 생성 모두 건너뛴다. 웹 화면 생성 여부와 독립적이다.
- `backend.auth.roles`가 적혀 있으면 모르는 키 MFP-003(check)이고, 루트 `roles`로 옮기라는 안내가 붙는다(`retiredKeys`).
- MFL-002(역할 어휘 ↔ 역할 클레임), MFL-003(어휘 중복)은 이전부터 은퇴(`retired: true`)다. 역할 클레임 모양(MFV-017), 클레임 해석(MFV-032), 메뉴 역할 필드(MFV-020)는 역할 어휘와 무관하여 그대로다.
- 교차 규칙: roles ⊆ 역할 클레임 열 CHECK 값(pg-mf PGMFV-004), TANGDOWN `IsInRole` 역할 ⊆ roles·예약 역할(tg-mf TGMFV-002), 화면 `data-roles` ⊆ roles·예약 역할(st-mf STMFV-002). 후보(구현하지 않음): roles ↔ 역할 클레임(`roles`가 비지 않으면 `claims`에 `Role`·`Roles`).

## 파싱 진단 (parser, 모두 check)

| ID | 레거시 동작 |
|---|---|
| MFP-001 | parse 오류(줄 0) |
| MFP-002 | 첫 오류 하나, 줄만 |
| MFP-003 | KnownFields로 첫 하나만, 열 없음. 없앤 키(`frontend.theme`, `frontend.design`, `frontend.style`, `domains`, `backend.auth.roles`, `backend.databases`, `metadata.favicon`, `metadata.og_image`)에는 옮길 곳을 알리는 안내(Advice)를 붙인다(`retiredKeys`) |
| MFP-004 | yaml.v3는 숫자→문자열을 조용히 받았다 |
| MFP-005 | yaml.v3 오류(첫 하나) |
| MFP-006 | 첫 문서만 읽고 나머지는 조용히 버렸다 |
| MFP-007 | 지원하지 않는다 |
| MFP-008 | 조용히 잘랐다 |

## 레거시에서 버리거나 옮긴 규칙

| 옛 ID | 처리 | 이유 |
|---|---|---|
| OBS-002 | 제외 | OpenAPI 경로와 맞대는 교차 규칙인데, 생성기가 `observability.metrics`를 읽지 않아(`/metrics`를 만들지 않음) 대상이 없다 |
| SEC-05 | ft-mf FTMFV-001로 옮김 | rate_limit 키 ↔ features op |
| SEC-04 | 제외 | 생성기가 `backend.http.overrides`를 읽지 않아 대상이 없다 |
| XNA-90, XNC-90, XNQ-90, XNS-90 | 제외 | DDL·sqlc와 맞대는 교차 규칙 |
| XDN-02, XDN-03, XDN-06 | pg-mf로 옮김 | PGMFV-001·002·003 |
| XDN-01, XDN-05, XDN-07 | MFV-011, MFV-013, MFV-014로 옮김 | 실제로는 manifest 단독 판정 |
| C-10 | MFV-025/026/027로 나눔 | 진단마다 한 사실 |
| C-19 | MFV-033/034로 나눔 | 같음 |
| C-9 | MFV-005로 축소 | OpenAPI는 go+gin, OpenCLI는 go+cobra, 여러 계약이면 go이고 framework 없음 |
| XDN-04, TM-45 | 되살리지 않음 | 레거시에서 이미 폐기됐는데 코드가 남아 있었다(R-56). 시험 `rules_retired_test.go`가 막는다 |
| SEC-401 | MFV-008 | 레거시는 KnownFields가 먼저 막아 실제로 나오지 않았다(R-46). 새 파서는 `secret` 키를 받아 이 규칙이 낸다 |

## 경로 판단 결과

85개 규칙 중 그래프 32개(38%), 단순 53개(은퇴한 MFL-002·003, MFV-048..051은 세지 않는다). 면제와 연쇄 억제가 모두 적용되는 MFV-006, MFV-023, MFV-024는 연쇄 억제에만 센다.

| 그래프 이유 | 규칙 | 개수 |
|---|---|---|
| 면제(except) | MFV-022, MFL-007, MFL-004, MFL-008, MFV-028..032, MFL-009..010, MFV-036, MFV-041, MFV-042, MFV-052, MFV-019, MFV-020, MFV-011, MFV-012 | 19 |
| 연쇄 억제(supersedes, 앞서거나 가려짐) | MFV-006, MFV-010, MFV-046, MFV-023, MFV-024 (+ 가려지는 MFV-022, MFL-007, MFL-004) | 5 |
| lint waiver만 | MFL-001, MFL-005, MFL-006, MFL-011, MFL-012, MFL-013, MFL-014, MFL-015 | 8 |

waiver만으로 그래프가 된 8개를 빼면 24개(28%)다. MFV-040·MFV-043은 초안에서 X-METRICS-OFF 면제를 두었으나, 메트릭을 꺼도 잘못된 경로·버킷 값은 고칠 결함이라 면제를 빼고 단순으로 옮겼다.

## 공개 API (코드 목록·문법서)

| 이름 | 뜻 |
|---|---|
| `CodeInfos() []diagnostic.CodeInfo` | `codes.yaml`의 진단 코드 전부(요약, legacy, 설명, 예, 고치는 법). `yongl manifest codes`, `yongl explain` |
| `Grammar string` | `GRAMMAR.md`(manifest.yaml 문법서). `yongl manifest grammar` |
| `Options.Dir string` | 브랜드 이미지 규칙(MFV-062..065, MFL-015)과 app 배치 규칙(MFV-066..068, MFV-045의 폴더 비교, MFV-077)이 파일을 읽는 명세 폴더. 비면 그 규칙들(MFV-045는 폴더 비교만)은 아무것도 내지 않는다(문서만 보는 검사). `yongl check`·`yongl manifest check`가 채운다 |
| `AppDirs(specs) []string` | 명세 폴더의 app 폴더 이름(바로 아래 폴더 중 `api`·`services`·`frontend`·`style.css`·`tests` 하나라도 가진 것, 숨은 폴더·`dbs`·`internal` 제외, 이름 순). 검사(MFV-066..067)와 yongl 판독·생성이 같은 판정을 읽는다 |
| `ControllerOpenAPI`, `ControllerOpenCLI`, `ControllerAsyncAPI` | 계약 종류의 이름. 종류와 app 폴더 안 파일의 표는 `contracts` 한 곳이다 |
| `Effective.Controllers`, `Effective.Has(kind)`, `Effective.Only(kind)`, `Effective.Mixed()` | 선언한 계약 종류(정해진 순서), 그 종류가 있는지, 그 하나뿐인지, 복합인지(여럿이거나 `asyncapi`가 있음). 계약에 따라 갈리는 곳은 문자열을 견주지 않고 이것을 부른다 |
| `AppName(name) string` | app 이름이 될 수 없는 이유(소문자 kebab 아님, manifest 루트 키, 공용 폴더). 되면 빈 문자열 |
| `Effective.App(name) EffectiveApp` | app 하나의 실효 값(블록이 없으면 루트 값을 물려받는다) |
| `AppOpenAPI`, `AppOpenCLI`, `AppAsyncAPI`, `AppServicesDir`, `AppFrontendDir`, `AppStyle`, `AppTestsDir`, `SharedDBsDir`, `SharedInternalDir` | app 폴더 안 고정 위치와 공용 폴더 이름 |
| `BrandImages() []BrandImage` | 브랜드 이미지 세트(파일 이름과 크기, 순서 고정). 검사(MFV-063·064)와 생성기(`pkg/generate`)가 같은 표를 읽는다 |
| `Check(doc, opt) Report` | 규칙 표 전체로 검사한다. 결과는 모두 진단이다: 판정 그래프를 만들거나 평가하지 못하면(tangine이 노드를 거부해 패닉, 우선순위 순환, 규칙 패닉) tangine 원문을 메시지에 담은 MFV-056(내부 오류, 규칙이 아니라 규칙 표에 없다) 하나가 `Diagnostics`에 들어가 생성을 막는다. 맨 `error`는 돌려주지 않는다 |
