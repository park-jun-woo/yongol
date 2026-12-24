# pkg

yongol이 읽는 SSOT(Single Source of Truth)와 그 패키지를 정리한다. 현재 설계 기준이다.

## SSOT

| # | SSOT | 파일 | 담는 결정 | 패키지 | 진단 접두사 |
|---|---|---|---|---|---|
| 1 | Features | `<app>/features.yaml` 또는 `<app>/features/` (app마다 하나, manifest `features`로 지정, 폴더는 안의 yaml을 합친다) | 기능 묶음(`features` → `ops`), op·path, op별 데이터 CRUD, op 트랜잭션 예외(`transaction: false`만, 없으면 쓰기가 있을 때 자동), 테이블 표시 이름·관계·상태 전이 구조. 사람이 보는 유일한 층 | `features` | `FTP`/`FTV`/`FTL` |
| 2 | Manifest | `manifest.yaml` (공용) | 역할 어휘(최상위 `roles`, 필수, 항목 `id`·`desc`; 예약 역할 `guest`·`signed`·`admin`은 선언이 선택), 인증, 보안, 인프라, app 덮어쓰기(app 이름을 최상위 키로: `route_prefix`·`auth_mode`·`cors`·`domains`(호스트 목록)·`roles`(그 app에 들어올 수 있는 역할)). DB는 적지 않는다(`dbs/` 폴더가 정한다, `backend.databases`는 없앰). `frontend.enabled` 필수(MFV-058): `false`만 프런트엔드 꺼짐(순수 백엔드, Style·STML 없음), `true`면 `lang`·`framework` 필수(MFV-059). `backend.tangdown`(TANGDOWN 표면 언어 `ko`·`en`) 필수(MFV-060). | `manifest` | `MFP`/`MFV`/`MFL` |
| 3 | Hurl | `<app>/tests/*.hurl` | HTTP 시험(smoke, scenario, invariant) | `hurl` | `HUP`/`HUV`/`HUL` |
| 4 | Style | `<app>/style.css` (app마다 완결된 시트 하나, 공용 시트·덮어쓰기 없음) | Tailwind v4 CSS의 부분집합: `@theme` 토큰(색, 글꼴, 반경, 기준점 등)과 `@layer components`의 컴포넌트 클래스(`@apply`). 레거시 `DESIGN.md`를 대체 | `style` | `CSP`/`CSV`/`CSL` |
| 5 | STML | `<app>/frontend/`: 페이지·`layouts/`·`sitemap.html`·`components/*.yaml`(컴포넌트 계약; 구현 `*.tsx`는 11 Components) | 화면 배선: 경로, 레이아웃, 접근, 화면이 부르는 op(`data-fetch`·`data-action`), op와 컴포넌트 사이 ctx 키(`data-in`·`data-out`), 컴포넌트 계약(props·이벤트), 뼈대 요소의 `class`(`style.css`의 컴포넌트 클래스만). 표시·반복·입력은 컴포넌트가 한다. 파서·단독 검사·React 생성기는 yongol 밖 [stml](https://github.com/park-jun-woo/stml) 모듈(`stml.ParseDir`·`Check`·`Grammar`·`CodeInfos`, `stml/react.Generate`)이고, yongol은 진단을 필드별로 옮겨 받는다 | `stml` (외부 모듈) | `STP`/`STV`/`STL` |
| 6 | OpenAPI | `<app>/api/openapi.yaml` (operationId는 app끼리도 겹치지 않는다, OAV-008) | API 계약: 경로, 스키마, 응답 코드 | `openapi` | `OAP`/`OAV`/`OAL` |
| 7 | TANGDOWN | `<app>/services/**/*.md` | 서비스 흐름, 권한, 상태 전이의 조건·효과. 레거시 SSaC·Rego·stateDiagram을 대체. 표면 언어는 manifest `backend.tangdown` | `tangdown` | 엔진 `TGP-NNN`/`TGV-NNN`/`TGL-NNN`(tangdown 코드 그대로), 프로파일 `YGP`/`YGV`/`YGL` |
| 8 | DDL | `dbs/<DB 이름>/*.sql` | 테이블, 열, 제약, 인덱스. **폴더가 곧 DB**다: `dbs/` 아래 폴더 하나가 DB 하나이고 폴더 이름이 DB 이름이다(manifest에 DB 설정·기본 DB 없음). DDL은 그 폴더 바로 아래 `*.sql`, `dbs/` 바로 아래 파일은 PGP-001. 인증 DB는 `auth.user_table`을 정의한 DB이고, 내장 백엔드 테이블(refresh 저장소·outbox 등, 지금은 생성하지 않음)도 그 DB에 둔다(트랜잭션·outbox 원자성). `yongl check`는 DB 여럿을 받지만 `yongl gen`은 아직 DB 하나만(둘 이상은 PGV-006) | `postgres` → `schema` | `PGP`/`PGV`/`PGL` |
| 9 | Models | `dbs/<DB 이름>/models/<featureId>/*.sql` | Model이 하는 DB 접근: 이름 붙은 sqlc 쿼리, 결과 개수. 쿼리는 놓인 DB 폴더의 DB에 붙는다. 쿼리 이름은 모든 DB를 통틀어 유일하고(MOV-001) 쿼리·TANGDOWN Model 이름(`yongol/model`.`<쿼리 이름>`)에 DB 별칭이 없다. `models/` 아래는 features의 feature id 한 단계뿐이다(깊이 고정, 다른 배치는 허용하지 않음). 파일 하나 = 모델 하나(`models/post/posts.sql` → Post). 배치 위반은 MOP-010(바로 아래 `.sql`)·MOP-011(더 깊은 폴더)·MOP-012(`.sql`·`.md` 아닌 파일) | `postgres` → `schema` | `MOP`/`MOV`/`MOL` |
| 10 | TS (tangstd·커스텀 함수) | `yongol/internal/**/*.go` (폴더 하나 = Go 패키지 하나, TANGDOWN 참조 경로 `internal/<경로>`) | TANGDOWN이 부르는 host 함수의 등록(패키지의 `var Funcs = tangine.Registry{…}`: 이름, 함수, 종류 rule·do)과 Usage 계약(`in:`/`out:`), 그리고 그 구현. 선언이 아니라 Go 코드로 된 유일한 SSOT다. 승인 잠금(`.yongol`) 대상은 아니다. 커스텀 함수는 I/O를 하지 않는다(TSV-011, 아래 "층마다 맡는 I/O") | tangdown `pkg/custom`(yongol 밖, import해 쓴다) | `TSP`/`TSV`/`TSL` |
| 11 | Components | `<app>/frontend/components/<name>.tsx` (app 폴더 기준 고정 위치, 계약 `<name>.yaml`과 같은 이름)과 공유 모듈 `<app>/frontend/components/_<name>.ts`·`_<name>.tsx`. app마다 하나다 | 화면에 그려지는 것: 표시, 반복, 입력, 상호작용. STML 계약(props·이벤트)을 구현하는 React 컴포넌트이고 사람이 쓴다. STML은 컴포넌트를 배선만 하고 내용은 읽지 않으므로(stml `GRAMMAR.md` §8) 이 층은 STML과 따로 선다. 생성기는 파일을 그대로 옮긴다. 컴포넌트가 import하는 npm 패키지는 manifest `frontend.packages`에 버전과 함께 적고, 생성기가 `package.json` `dependencies`에 합친다. 아직 check 규칙이 없다 | — (없음) | `COP`/`COV`/`COL` (규칙은 아직 없음) |
| 12 | OpenCLI | `<app>/api/opencli.yaml` (바이너리 이름은 app끼리 겹치지 않는다, OCV-002) | 명령 계약: 명령, 인자, 플래그, 종료 코드 | `opencli` | `OCP`/`OCV` |
| 13 | AsyncAPI | `<app>/api/asyncapi.yaml` (WebSocket 경로는 app끼리 겹치지 않는다, AAV-014) | 메시지 계약: 채널, 받는 메시지와 답, 먼저 보내는 메시지, 연결의 인증. protocol이 `ws`·`wss`인 문서는 `backend.controller`에 `asyncapi`가 있으면 서버로, 없고 업무가 `yongol/async`의 `Frames`를 부르면 바깥 서버의 클라이언트로 검사하고 생성한다. 부르지 않으면 읽지 않는다. 그 밖의 protocol은 생성하지 않는다 | `asyncapi` | `AAP`/`AAV` |

### 배치: 공용과 app

폴더가 곧 app이다. app이 하나뿐이어도 app 폴더를 둔다.

| 자리 | 담는 것 |
|---|---|
| `yongol/` (공용) | `manifest.yaml`, `dbs/`(DDL·Models), `internal/`(TS), 브랜드 파일(manifest `metadata.logo`·`metadata.images`) |
| `yongol/<app>/` (app마다) | `features.yaml`(또는 manifest `features`가 정한 자리), `api/`(선언한 계약의 `openapi.yaml`·`opencli.yaml`·`asyncapi.yaml`), `services/`, `frontend/`, `style.css`, `tests/`, 승인 잠금 `.yongol` |

app의 계약은 manifest `backend.controller`가 정한다. `openapi`(기본)면 `api/openapi.yaml`, `opencli`면 `api/opencli.yaml`(패키지 `opencli`), `asyncapi`면 `api/asyncapi.yaml`(패키지 `asyncapi`)이고(선언하지 않은 `ws`·`wss` 문서는 업무가 `yongol/async`의 `Frames`를 부를 때만 그 계약으로 읽는다), 목록이거나 `asyncapi`가 있으면(복합) app마다 그 가운데 하나 이상을 둔다(MFV-077). 복합에서는 op `path`의 꼴이 어느 계약으로 나가는지 정하고(한 op가 여러 계약으로 나가면 `path`를 목록으로), 교차 검사는 자기 계약의 path를 가진 op만 맞춘다. Hurl은 OpenAPI 계약이 있는 app에만 있다. `opencli`와 서버 계약을 함께 선언하면 서버는 명령이 띄운다: `yongol/serve`.`Run`을 부르는 명령이 하나도 없으면 OCTGV-002. `opencli`가 없으면 `cmd/main.go`가 띄운다.

app 이름은 kebab-case이고 manifest 최상위 키·공용 폴더 이름과 겹치지 않는다. manifest에 app 이름의 최상위 키가 있으면 그 app의 `route_prefix`·`auth_mode`·`cors`·`domains`·`roles`를 덮어쓰고, 키가 없는 app 폴더는 최상위 값을 물려받는다. 폴더 없는 app 키는 오류다. `route_prefix`는 app끼리 겹치지 않는다. 교차 검사는 한 app 안에서만 짝을 맞추고(공용 SSOT와는 맞춘다), app끼리는 이름과 경로의 중복만 본다(operationId OAV-008, 바이너리 OCV-002, WebSocket 경로 AAV-014).

### 층마다 맡는 I/O

TANGDOWN 문서가 지휘자다. model을 불러 데이터를 가져오고, 함수(tangstd·커스텀·`yongl import` 클라이언트)를 불러 처리하고, model로 써 넣는다.

| 대상 | 층 |
|---|---|
| DB | model (Models의 sqlc 쿼리) |
| 외부 API | `yongl import`가 외부 OpenAPI에서 만든 클라이언트(`yongol/internal` 아래, 첫 줄 `// Code generated by yongl import. DO NOT EDIT.`)를 TANGDOWN에서 call |
| 파일·세션·캐시·큐·메일 같은 기반 I/O | tangstd 함수(백엔드는 manifest가 고르고 생성기가 주입). DB는 쓰지 않는다 |
| 커스텀 함수(TS) | 순수 계산만. 받은 값만 처리하고 I/O를 하지 않는다(TSV-011: DB·네트워크·프로세스 패키지 import와 `os` 파일 함수 금지, 생성 클라이언트와 `_test.go`는 제외) |

함수는 DB를 직접 만지지 않고, DB를 감싼 저장소를 주입받아 쓰지도 않는다(그러면 features `data`에 안 보이는 DB 접근이 된다). tangstd는 프로젝트가 소유하지 않으므로(외부 라이브러리) yongol이 검사하지 않는다. tangstd 쪽 규칙(DB 접근 금지, DB를 감싼 주입 저장소 금지)은 tangstd 저장소의 자체 시험이 지킨다.

진단 코드는 모두 `<두 글자><P|V|L|C>-<세 자리 번호>`다(예: `FTP-001`, `MFV-012`, `CSL-001`, `YGC-001`). `P`는 파싱(읽기·문법 오류, 파서가 거부하거나 무시한 입력), `V`는 검증(단독 의미 규칙 위반)이고 둘 다 수준 `check`다. `L`은 린트(권고)이고 수준 `lint`다. `C`는 CLI(yongl 명령줄을 잘못 부름: 모르는 명령, 인자·플래그, 모르는 코드)이고 수준 `check`다. `C`는 `YG`에만 붙는다(`YGC` 전용). 글자와 수준은 늘 같이 가서, 규칙의 수준이 바뀌면 코드도 바뀐다. 번호는 SSOT·글자마다 `001`부터 매긴다. TANGDOWN은 둘로 나뉜다. `TG`는 TANGDOWN 엔진(tangdown 라이브러리)이 낸 진단이고, tangdown의 규칙별 코드(`TGP-020`, `TGV-030`, `TGL-005` 꼴)를 그대로 전달한다. 이 코드들은 yongol `codes.yaml`에 없고 tangdown 저장소 `DIAGNOSTICS.ko.md`가 설명한다(`yongl explain`은 모른다). `YG`는 yongol 자체다: `YGP`·`YGV`·`YGL`은 TANGDOWN 프로파일 규칙, `YGC`는 yongl 명령줄(`cli/codes.yaml`)이다. 교차 검사 패키지(아래 "교차 검사 간선")의 코드는 두 SSOT의 네 글자 꼴(`FTOAV-001`, `CSSTL-001`; tangstd [`go/pkg/diagnostic/README.md`](https://github.com/tangine/tangstd/blob/main/go/pkg/diagnostic/README.md)의 "진단 코드 형식")이다(예외: TANGDOWN이 다른 SSOT와 맞추는 YGV-033 features op ↔ op 문서, YGV-034 TANGDOWN 호출 ↔ `Funcs`는 tangdown 코드에 둔다). 형식과 글자↔수준 일치는 `diagnostic.CheckCode`가 검사하고, 각 패키지 시험이 자기 코드 전부에 부른다. 코드 목록의 SSOT는 패키지마다 루트의 `codes.yaml`이다(코드, 요약, 레거시 이름, 설명, 예시, 고치는 법, 은퇴; 수준은 코드 글자에서 나오므로 적지 않는다). Go 상수는 `diagnostic.GenerateCodes`가 `codes_gen.go`로 만들고(생성 명령은 나중에 `yongl gen`에서), 옛 코드 → 새 코드 대응은 각 항목의 `legacy`에 있다. DDL·Models 코드는 `schema/codes.yaml` 하나에 함께 있다.

### 단위별 결정과 전체 결정

| | 단위별 결정 | 전체에 걸친 결정 |
|---|---|---|
| 기능 | — | Features |
| 백엔드 | OpenAPI, TANGDOWN (endpoint마다), TS (함수 패키지마다) | Manifest |
| 데이터 | Models | DDL |
| 프런트 | STML (화면마다), Components (컴포넌트마다) | Style |

### 레거시에서 바뀐 것

| 레거시 | 지금 |
|---|---|
| SSaC (`service/**/*.ssac`) | TANGDOWN (`services/**/*.md`) |
| OPA Rego (`policy/*.rego`) | TANGDOWN |
| Mermaid stateDiagram (`states/*.md`) | 구조는 features `tables.<t>.states`, 조건·효과는 TANGDOWN. 다이어그램은 보기 전용 출력 |
| `DESIGN.md` | `style.css` (Tailwind v4 부분집합). 서비스 이름·로고·브랜드 이미지(파비콘, 앱 아이콘, og 이미지) 같은 브랜드 자산은 manifest metadata(`title`, `logo`, `images`) |
| func 명세 (`func/**`) | 없앰. TS(`yongol/internal/**/*.go`) host 함수 패키지의 `var Funcs = tangine.Registry{…}`(이름, 함수, Usage `in:`/`out:`)가 맡음. TANGDOWN은 `Funcs`에 있는 함수만 부른다. 구 XFF-41 순수성 규칙(DB·네트워크 import 금지)은 TSV-011이 잇는다 |

## SSOT가 아닌 것

| 파일 | 뜻 |
|---|---|
| `.yongol` | features 승인 잠금. 결정이 아니라 승인 기록 |
| `dbs/<DB 이름>/sqlc.yaml` | sqlc 도구 설정. DB 폴더마다 하나(`schema: .`, `queries`는 `models/<featureId>` 폴더들, Go 출력은 생성 백엔드의 `internal/db`) |
| Tailwind가 만든 CSS | `style.css`에서 생성하는 산출물 |

승인 잠금 검사는 일부만 구현한 상태다. `.yongol`이 있으면 feature별 해시를 대조하고, 없으면 검사를 건너뛴다. 잠금이 없을 때 모든 feature를 미승인으로 보는 것 같은 엄격한 검사는 구현에 방해되지 않을 때 나중에 더한다.

## 교차 검사 간선 (안)

교차 검사는 모든 SSOT 짝을 잇지 않는다(짝마다 이으면 N²로 불어난다). OpenAPI와 TANGDOWN을 중심으로 잇는다. 아래는 2026-12-11 논의의 안이다. 약자는 진단 접두사의 두 글자다. 구 yongol 규칙을 옮기며 MF와 맞대는 간선 둘(ST ↔ MF, PG ↔ MF)을, API 키를 더하며 OA ↔ MF를 더했다. 열다섯 간선이 모두 패키지로 구현되어 `yongl check`(명세 전체)에서 돈다(조건은 `yongol/cli/services/check/`의 `inspect-*` 사안).

| SSOT | 간선 | 상대 |
|---|---|---|
| OA | 6 | ST, FT, TG, HU, PG, MF |
| TG | 4 | OA, MO, PG, MF |
| PG | 5 | OA, TG, MO, FT, MF |
| FT | 3 | OA, PG, MF |
| MF | 5 | TG, FT, ST, PG, OA |

```
CS ─ ST ─┐
    HU ──┼─ OA ─── TG ─┬─ MO ─┐
    FT ──┘             └──────┴─ PG
```

| 간선 | 패키지(Go 이름) | 코드 |
|---|---|---|
| CS ↔ ST | `cs-st` (`csst`) | `CSST` |
| ST ↔ OA | `st-oa` (`stoa`) | `STOA` |
| HU ↔ OA | `hu-oa` (`huoa`) | `HUOA` |
| FT ↔ OA | `ft-oa` (`ftoa`) | `FTOA` |
| OA ↔ TG | `oa-tg` (`oatg`) | `OATG` |
| OA ↔ MF | `openapi`(`CheckManifest`) | `OAMF` |
| OA ↔ PG | `oa-pg` (`oapg`) | `OAPG` |
| TG ↔ MO | `tg-mo` (`tgmo`) | `TGMO` |
| TG ↔ PG | `tg-pg` (`tgpg`) | `TGPG` |
| MO ↔ PG | `mo-pg` (`mopg`) | `MOPG` |
| FT ↔ PG | `ft-pg` (`ftpg`) | `FTPG` |
| FT ↔ MF | `ft-mf` (`ftmf`) | `FTMF` |
| TG ↔ MF | `tg-mf` (`tgmf`) | `TGMF` |
| ST ↔ MF | `st-mf` (`stmf`) | `STMF` |
| PG ↔ MF | `pg-mf` (`pgmf`) | `PGMF` |

OpenCLI와 AsyncAPI의 교차 검사는 따로 패키지를 두지 않고 계약 패키지 안에 있다: `opencli`의 `FTOC`(features)·`OCTG`(TANGDOWN), `asyncapi`의 `FTAA`(features)·`AATG`(TANGDOWN)·`AAMF`(manifest).

## CLI `yongl`

`yongl`은 SSOT를 다루는 CLI다(명령 진입점은 생성한 `cmd/yongl`, 명령이 부르는 호스트 함수는 `cli` 패키지): `yongl check PATH`(명세 폴더 전체를 `yongol.ParseAll`로 읽고 SSOT마다 단독 검사, 그 뒤 교차 검사: TANGDOWN의 YGV-033·YGV-034와 위 간선 열다섯, OpenCLI·AsyncAPI의 교차 검사. 양쪽 SSOT에 check 진단이 없을 때만), `yongl <SSOT> check PATH`(파싱 + 단독 검사, 교차 검사 아님), `yongl <SSOT> help`, `yongl <SSOT> grammar`(패키지 `GRAMMAR.md`, `go:embed`한 `Grammar`), `yongl <SSOT> codes`(패키지 `codes.yaml`, `CodeInfos()`), `yongl explain <CODE>`(교차 코드와 TS 코드도 찾는다. 교차 패키지의 하위 명령은 없다). SSOT 이름은 `features`, `manifest`, `hurl`, `style`, `stml`, `openapi`, `opencli`, `asyncapi`, `tangdown`, `ddl`, `models`. TS는 아직 `yongl <SSOT>` 명령이 없다(`yongl check`가 `ParseAll`로 읽어 검사하고, `explain`이 코드를 찾는다). 검사 로직은 CLI에 없고 패키지 공개 API를 그대로 부른다. 종료 코드는 0(check 진단 없음, lint만 있어도 0), 1(check 진단 있음), 2(사용법 오류). 명령 계약은 `yongol/cli/api/opencli.yaml`, 명령마다의 업무는 `yongol/cli/services/project/`에 있다. 각 패키지의 `GRAMMAR.md`는 AI가 그 SSOT를 처음부터 바르게 쓰기 위한 문법서이고, 그 안의 바른 예(```` ```<lang> ok ````)는 패키지 시험이 실제 파서·검사에 돌려 check 진단 0을 확인한다.

## 공용 패키지

| 패키지 | 내용 |
|---|---|
| tangstd [`go/pkg/diagnostic`](https://github.com/tangine/tangstd/tree/main/go/pkg/diagnostic)(yongol 밖, import해 쓴다) | 모든 SSOT가 함께 쓰는 진단 타입(위치 file:line:col, Level check/lint, Code, Message 등)과 codes.yaml 도구 |
| `schema` | DB 중립 모델(테이블, 쿼리). dialect 패키지(`postgres`)가 채운다 |
| `yongol` | 모든 SSOT 파싱 결과를 담는 `Fullstack` 컨테이너와 그것을 채우는 `ParseAll(specsDir)`(manifest가 정한 자리와 고정 자리에서 모든 SSOT와 `internal/`을 읽는다. DB는 `dbs/` 아래 폴더마다 `Databases[<폴더 이름>]`, DB 사이 쿼리 이름 겹침은 MOV-001. 검사는 하지 않는다) |
| `generate` | `yongl gen SPECS ARTS`가 부르는 생성기(Go API `Generate`). 레거시 `yongol generate`를 따른다: 외부 생성기는 PATH의 CLI(`OpenAPI`: oapi-codegen `-generate types,strict-server,gin`, v2.9.0 이상; `SQLC`: DB 폴더 `yongol/dbs/<DB 이름>`에서 사용자 `sqlc.yaml`로 `sqlc generate`, Go 출력은 `<arts>/backend/internal/db`여야 한다. 생성은 아직 DB 하나만: `Check`가 DB 둘 이상을 PGV-006으로 알리고 `yongl gen`이 그 진단으로 거부한다). `Generate`: `yongol/internal/**` → `artifacts/backend/internal/**`, `yongol/<app>/tests/**/*.hurl` → `artifacts/tests/<app>/`, 프런트엔드가 켜졌으면(`Effective.Frontend`) STML 사이트와 OpenAPI 문서가 있는 app마다 stml `react.Generate`로 React 앱(`artifacts/frontend/<app>/`, app이 하나여도; 입력: 사이트, OpenAPI op 표 — 대문자 메서드·경로·경로·쿼리 매개변수와 형·JSON 요청 본문 맨 위 필드·실효 보안이 빈 op는 공개 — 와 OpenAPI 원문, 패키지 이름 `frontend.name`(없으면 `metadata.name`), `frontend.auth`(저장소는 `Resolve` 기본값), 그 app의 `style.css` 원문)(`Generate`는 덮어쓰기만 하고 지우지 않는다. `yongl gen`이 부르기 전에 ARTS를 지운다), manifest `backend.module`이 있으면 Go gin 백엔드 골격(백엔드는 하나, OpenAPI 문서가 있는 app마다 `route_prefix` 라우트 그룹; app `domains`가 있으면 그 그룹은 목록 밖 Host에 404, app `roles`가 있고 `backend.auth`가 있으면 인증된 요청의 역할(클레임 `Role`·`Roles`, 하나만 맞으면 된다)이 목록에 없을 때 403, 공개 op는 통과): `go.mod`(tangine, tangstd 계열, 필요하면 tangcore/go; `go mod tidy`는 `yongl gen`이 돌린다), `internal/api/<app 패키지>`(app마다 oapi-codegen, 패키지 이름은 app 이름에서 `-`를 뺀 것), `internal/db`(sqlc, 겹친 import 정리)·`internal/model`(`yongol/model`: sqlc 쿼리마다 do, kebab 인자 → sqlc 매개변수, 행 → kebab 키 map `result`, `Tx`), `internal/convert`(JSON 수는 정수면 int64, 그 밖은 float64: ID가 float64를 거치지 않는다), `internal/tangdown/<app 패키지>/services/<디렉터리>`(TANGDOWN 패키지 = services 디렉터리 하나마다 Go 패키지 하나, tangdown `GeneratePackage`로 문서마다 파일과 공용 보조 파일; 참조 별칭의 백엔드 import 경로는 `GenerateOptions.Imports`), `internal/service`(op마다 다리: 맥락 `request`·`query`·`client`·`current-claim` → 업무 do → tangstd `ServiceError` 상태별 응답 타입 또는 tangstd `response.Value`를 가장 작은 2xx 응답 타입이나 gin 직접 쓰기로; 쓰기 쿼리를 부르는 업무는 트랜잭션, features op `transaction: false`면 안 엶; op 문서가 없으면 501), `internal/middleware`(JWT `backend.auth`, 정수 클레임은 int64, op별 요청 제한 `backend.rate_limit`, app 호스트 제한 `Hosts`, app 역할 제한 `AppRoles`), `cmd/main.go`(gin, 신뢰 프록시, CORS, DB 풀, `auth.Configure`, `RegisterHandlers`). 계약이 `opencli`면 app마다 `cmd/<info.binary>/main.go`(Cobra). 명령과 서버 계약이 함께 있으면(`Effective.Serves`) 명령 진입점과 서버 산출물을 함께 만들고 `cmd/main.go` 대신 `internal/serve`(`yongol/serve`: `Run`이 HTTP·WebSocket 서버와 큐를 띄우고 SIGINT·SIGTERM까지 막는다)를 만든다. AsyncAPI 서버 문서(`ws`·`wss`)가 있으면 `internal/async`(연결과 프레임의 공용 런타임)와 `internal/async/<app 패키지>`(`yongol/async`: send 오퍼레이션마다 do 하나)를 만들고, `internal/service`에 receive마다 다리를 둔다. 클라이언트 문서면 전송 없이 `internal/async`의 `Contract`(프레임 가르기·검증·부호화)와 `Frames`·send do를 만들고 같은 다리에 잇는다. 이때 명령이 없으면 `cmd/main.go`가 `internal/serve`를 부른다. TLS 리스너는 최소 1.3이다. `internal/serve`는 `internal/service`를 import하지 않는다(업무 패키지가 `internal/serve`를 부르므로 순환이 된다): 인터페이스 `Handlers`를 선언하고 진입점이 `serve.Init`으로 넘긴다. 라우터·미들웨어·인증·큐 조립은 `templates/server_parts.go.tmpl` 한 벌을 `cmd/main.go`와 `internal/serve`가 함께 쓴다. 템플릿은 `templates/*.tmpl` |
| `external` | `yongl import OPENAPI OUT`의 생성기. OpenAPI 3 문서(파일·URL)의 operation마다 TANGDOWN do(`func X(ctx tangine.Context, backing tangine.Backing) error`)를 OUT(보통 `yongol/internal/<이름>`)에 Go 패키지로 쓰고 `var Funcs`(Usage `in:`/`out:`)와 공용 HTTP 클라이언트를 함께 둔다. 입력은 매개변수·JSON 본문 속성의 kebab 이름과 `base-url-env`·`<스킴>-env`(환경 변수 이름), 출력은 2xx JSON 답 `result`, 2xx가 아니면 502 `ServiceError`. 생성 파일은 `// Code generated by yongl import. DO NOT EDIT.`로 시작해 TSV-011이 건너뛴다. 공개 API `Generate(source, out) (Report, error)` |

## 원칙

- 패키지마다 하위 패키지를 두지 않는다. 모델·파서·단독 검사를 한 패키지에 둔다.
- 못 읽거나 무시되는 입력을 조용히 버리지 않는다. 위치와 함께 진단한다.
- 파서에는 tangine을 쓰지 않는다. 검사 규칙은 if 2단계 이내면 Go로, 예외·면제·충돌·연쇄 억제가 있으면 tangine 그래프로 쓴다.
- 교차 검사(SSOT 사이 대조)는 단독 파서가 모두 갖춰진 뒤 따로 다룬다.
