# manifest.yaml 문법

`manifest.yaml`은 프로젝트 전체에 걸친 결정(생성 대상, 인증, 보안, 인프라, app별 덮어쓰기)을 담는 SSOT다. 이 문서는 처음부터 바르게 쓰기 위한 문법서다. 규칙 목록은 `yongl manifest codes`, 코드 하나의 설명은 `yongl explain MFV-012`로 본다. 검사는 `yongl manifest check <manifest.yaml 또는 명세 폴더>`다.

## 파일 위치와 specs 배치

- `<specs>/manifest.yaml` 한 파일이다. 이름은 바꿀 수 없다(폴더를 주면 그 안의 `manifest.yaml`을 읽는다). 없으면 MFP-001.
- **폴더가 app이다.** app이 하나뿐이어도 `yongol/<app>/` 폴더다. app 폴더에는 그 app만의 것을 고정 위치에 둔다. manifest는 이 경로들을 적지 않는다.

```
yongol/
├── manifest.yaml        # 공용: 프로젝트 하나에 하나
├── dbs/                 # 공용: DB 폴더(아래 "데이터베이스")
├── internal/            # 공용: 사용자 Go 패키지
└── <app>/               # app 하나(예 admin, public)
    ├── features.yaml    #   그 app의 features 카탈로그(아래 "features")
    ├── api/openapi.yaml #   OpenAPI 선택 시. OpenCLI는 api/opencli.yaml, AsyncAPI는 api/asyncapi.yaml. 여러 계약이면 app마다 하나 이상
    ├── services/        #   그 app의 TANGDOWN 문서
    ├── frontend/        #   그 app의 STML(components/ 포함)
    ├── style.css        #   그 app의 시트(공용 시트는 없다)
    └── tests/           #   그 app의 Hurl 시험
```

- app 폴더는 specs 바로 아래 폴더 중 `api`, `services`, `frontend`, `style.css`, `tests`, `features.yaml` 가운데 하나라도 가진 폴더다(숨은 폴더, `dbs`, `internal`은 app이 아니다). OpenAPI 모드에서 `api/openapi.yaml`이 없는 app도 읽지만 API가 없다.
- 교차 검사(features↔OpenAPI, TANGDOWN↔OpenAPI, STML↔OpenAPI, Hurl↔OpenAPI 등)는 같은 app 안의 문서끼리 대조한다.
- app 이름은 폴더 이름이다. 소문자 kebab(`[a-z][a-z0-9]*`를 `-` 하나로 잇는다)이고, manifest 루트 키(`metadata`, `backend`, `frontend` …)나 공용 폴더 이름(`dbs`, `internal`)과 겹치면 안 된다(MFV-067).
- specs 루트에 `api/`, `services/`, `frontend/`, `style.css`, `tests/`, `features.yaml`을 바로 두는 예전 단일 사이트 배치는 없어졌다. 남아 있으면 MFV-068(app 폴더로 옮긴다).
- 이 배치 검사(MFV-066·067·072와 MFV-045의 폴더 비교)는 명세 폴더를 알 때(`yongl check`, `yongl manifest check <specs>`)만 돈다.
- 데이터베이스는 manifest에 적지 않는다. `dbs/<DB 이름>/` 폴더 하나가 DB 하나다(아래 "데이터베이스").

## 읽기 규칙 (파싱)

파서는 엄격하다. 못 읽거나 무시되는 입력은 모두 위치(파일:줄:열)와 함께 진단하고, 파싱 진단이 하나라도 있으면 검증 규칙은 돌지 않는다.

- YAML 문서 하나만. `---`로 둘 이상 쓰면 MFP-006.
- 키는 아래 스키마에 있는 것만. 모르는 키는 MFP-003(메시지에 그 자리에서 쓸 수 있는 키 목록이 나온다).
- 키 이름은 대부분 snake_case다. 예외는 `apiVersion`, `frontend.defaultLayout` 둘뿐이다.
- 값의 YAML 타입이 맞아야 한다(MFP-004). 문자열 자리에 숫자·불을 쓰면 조용히 바꾸지 않고 오류다.
  - 문자열: `name: demo`, `period: 1m`처럼 따옴표 없이 써도 YAML이 문자열로 읽는 값은 그대로 된다. 숫자처럼 보이는 문자열(`"3600"`, `"8080"`)이나 `true`/`false`는 따옴표로 감싼다.
  - 정수: `port: 8080` (따옴표 없이). 실수: `sample_rate: 0.5` (정수도 받는다).
  - 불: `true` / `false`.
  - 목록: `[a, b]` 또는 `- a` 줄. 맵: 들여쓴 키 또는 `{k: v}`.
- 같은 맵에 같은 키 두 번은 MFP-005. 병합 키 `<<`는 MFP-007(키를 펼쳐 쓴다). 앵커·별칭(`&a`, `*a`)은 받는다.
- 값이 비면(`auth:` 뒤에 아무것도 없음, 또는 `~`) 그 키를 안 쓴 것과 같다. `auth:`만 적으면 인증 블록이 없는 것이다.
- 기본값은 파서가 채우지 않는다. 안 쓴 값은 비어 있고, 기본값은 `Resolve`가 정한다(아래 "기본값").

## 전체 구조

```
apiVersion: yongol/v1        # 필수, 이 값만
kind: Project                # 필수, 이 값만
metadata:                    # 필수
features:                    # 선택. features 카탈로그(파일 또는 폴더). 기본 features.yaml
roles:                       # 필수(빈 목록 가능). 모든 app이 함께 쓰는 역할 어휘
backend:                     # 필수
frontend:                    # 필수. enabled(true/false)를 꼭 쓴다. 순수 백엔드도 frontend: {enabled: false}
session: / cache: / queue:   # 선택. 내장 백엔드
file:                        # 선택. 파일 저장소
authz:                       # 선택
deploy:                      # 선택
<app>:                       # 선택. app 폴더 이름의 루트 키. 그 app만 덮어쓸 값(아래 "app 블록")
```

- 위 키가 아닌 루트 키 중 소문자 kebab 이름이고 값이 맵(또는 빈 값)인 것은 app 블록으로 읽는다. 그 밖의 모르는 루트 키는 MFP-003이다.

## metadata

| 키 | 값 | 뜻 |
|---|---|---|
| `name` | 문자열, 필수 | 프로젝트 이름(기계용). 생성물 이름, 2FA 기본 issuer, 트레이싱 service.name |
| `version` | 문자열, 필수 | 프로젝트 버전. 생략·빈 값·공백만 있는 값은 허용하지 않는다. 상속한 OpenCLI 실행 파일에 이 값을 표시한다. |
| `description` | 문자열 | 설명 |
| `title` | 문자열 한 줄 | 사람이 보는 서비스 이름(`<title>`, og:title). 비우면 `name`. 공백뿐이거나 줄바꿈·제어 문자가 있으면 MFV-053 |
| `logo` | 경로 | 로고 이미지. `.png`/`.webp`/`.svg`. 프런트엔드가 켜졌으면(`frontend.enabled: false`가 아니면) 필수(MFV-061) |
| `images` | 폴더 경로 | 브랜드 이미지 폴더. 정해진 이름의 파일만 둔다(아래 표). 없는 크기는 `logo`에서 파생한다 |

- 서비스 이름·로고·브랜드 이미지는 여기에 둔다. 색·글꼴·간격 같은 시각 설정은 `style.css`가 정한다.
- 경로는 다른 manifest 경로처럼 명세 폴더(`manifest.yaml`이 있는 폴더) 기준 상대 경로다(예 `brand/logo.png`, `brand/images`). `/`로 나누고 깨끗한 꼴로 쓴다. URL·절대 경로·역슬래시·`..`로 specs 밖에 나가는 경로·`./a`, `a//b` 같은 꼴은 MFV-054이다.
- `logo`의 확장자(대소문자 무시)가 `.svg`/`.png`/`.webp`가 아니면 MFV-055.
- 브랜드 자산은 프로젝트에 하나다. app별로 다르게 쓰는 키는 없다. 예전 키 `favicon`·`og_image`는 없어졌다(MFP-003, `images` 폴더의 `favicon.ico`·`og-image.png`로 옮긴다).

### 브랜드 이미지 세트

생성기는 아래 여섯 파일을 프런트엔드 `public/`에 낸다. `images` 폴더에 그 이름의 파일이 있으면 복사하고, 없으면 `logo`에서 파생한다.

| 파일 | 크기 | 파생 방법 |
|---|---|---|
| `favicon.ico` | 16·32·48을 한 ico에 | 투명 정사각 여백 |
| `apple-touch-icon.png` | 180×180 | 불투명 흰 배경(`#FFFFFF`) 위 로고 |
| `icon-192.png` | 192×192 | 투명 정사각 |
| `icon-512.png` | 512×512 | 투명 정사각 |
| `icon-maskable-512.png` | 512×512 | 불투명 흰 배경, 로고는 지름 80% 안전 원 안 |
| `og-image.png` | 1200×630 | 불투명 흰 배경 가운데 로고 |

- 파생 원본은 래스터 로고(`.png`/`.webp`)다. 긴 변이 512px보다 짧은데 파생할 이미지가 있으면 MFL-015(확대되어 흐려진다).
- SVG 로고는 래스터화하지 않는다. `/logo.svg`·`/favicon.svg`로 복사만 하므로 `images`에 여섯 파일이 모두 있어야 한다. 빠진 것이 있으면 MFV-065.
- 검사는 명세 폴더의 파일을 읽는다(`yongl check`, `yongl manifest check`). 로고·폴더가 없거나 읽히지 않거나 형식이 이름과 다르면(`favicon.ico`는 ICO, 나머지는 PNG, 로고는 PNG·WebP) MFV-062, 세트 밖 이름·하위 폴더는 MFV-063, 이름이 정한 크기가 아니면 MFV-064이다. png는 정확히 그 크기 하나, `favicon.ico`는 16·32·48을 모두 담는다(다른 크기가 더 있어도 된다).
- 생성물: `public/`에 여섯 이미지, `logo.<확장자>`(소문자), SVG면 `favicon.svg`, `site.webmanifest`(name은 `title`, 없으면 `name`. icons는 192·512·maskable 512). `index.html` head에 아이콘·apple-touch-icon·manifest 링크, title, description, og:title·og:description·og:image(상대 경로 `/og-image.png`, width·height), `twitter:card=summary_large_image`를 넣는다. app이 여럿이면 프런트엔드 app마다 같은 파일을 낸다.

## features

최상위 `features: <경로>`는 features 카탈로그의 위치다. features 카탈로그는 app마다 하나이고, 경로는 각 app 폴더 기준 상대 경로다(`yongol/<app>/<경로>`). 모든 app에 같은 경로가 적용된다. `tables`는 지금 app마다 그 app의 features 안에 적는다(app이 여럿이면 app마다 따로 선언한다). 역할은 features가 아니라 manifest 루트 `roles`에 적는다(아래).

- 파일 하나(`.yaml`, 예 `features.yaml`) 또는 폴더(예 `features` 또는 `features/`)를 적는다. 폴더면 그 안(하위 폴더 포함)의 `.yaml` 파일을 features 판독기가 모두 합친다. 폴더 규칙(`.yaml` 하나 이상, `.md`만 무시, `manifest.yaml` 금지)은 features 문법서에 있다.
- 확장자가 없으면 폴더로, 끝의 `/` 하나도 폴더 표시로 읽는다. 확장자가 있으면 `.yaml`(소문자 그대로)이어야 한다. `.yml`·`.YAML`도 MFV-057이다.
- `manifest.yaml`은 예약 이름이라 카탈로그 파일로 적을 수 없다. app 폴더 자신(`.`)은 그 app의 다른 문서를 담으므로 features 폴더가 될 수 없다.
- 안 쓰면 `features.yaml`(각 app 폴더의 파일 하나, `yongol/<app>/features.yaml`)이다. 폴더를 저절로 찾지 않는다. 카탈로그를 폴더로 나누려면 `features: features/`처럼 적어야 한다.
- URL·절대 경로·역슬래시·`..`로 app 폴더 밖에 나가는 경로·`./a`, `a//b` 같은 꼴·app 폴더 자신(`.`)·`manifest.yaml`·`.yaml` 아닌 확장자는 MFV-057이다. 파일·폴더가 있는지는 features 판독기가 읽을 때 본다.

## roles

```
roles:                           # 필수(빈 목록 가능), 사용자가 가질 수 있는 역할
  - id: editor                   # snake_case
    desc: 글을 쓰고 고칠 수 있는 사용자
```

- 역할 어휘는 모든 app이 함께 쓴다. 역할은 사용자가 승인하는 사업 결정이라 키를 빼는 기본값이 없다: 없으면(값 없는 `roles:` 포함) MFV-071, 선언할 역할이 없으면 `roles: []`.
- 항목은 `id`·`desc` 둘뿐이다. `id`가 비었거나 snake_case(소문자로 시작, `a-z`·`0-9`·`_`)가 아니거나 `desc`가 비면 MFV-072, 같은 `id` 두 번은 MFV-073. 다른 키는 MFP-003.
- 예약 역할 `guest`(로그인하지 않은 사용자), `signed`(로그인한 모든 사용자, admin 포함), `admin`(시스템 최고 관리자, 명시된 곳에서만 허용)은 선언하지 않아도 늘 있다. 선언하면 설명을 붙일 뿐 뜻은 그대로다.
- 역할을 가리키는 곳: `backend.auth.mfa.required_roles`(MFV-031), `<app>.roles`(MFV-074).
- 옛 features 카탈로그의 `roles` 키는 없어졌다(features 쪽에서 모르는 키).

## backend

`backend.controller`로 프로젝트 전체의 진입점을 고른다. 생략한 기존 프로젝트는 OpenAPI를 쓴다. 이 키는 빈 문자열이나 null로 두면 MFV-075다. AsyncAPI에서는 각 app의 `api/asyncapi.yaml`을 읽는다(asyncapi GRAMMAR.md). `asyncapi`를 선언하지 않은 프로젝트에서는 app이 바깥 서버에 접속하는 클라이언트일 때만 `ws`·`wss` 문서를 읽는다(그 문서 9절). OpenCLI에서는 각 app의 `api/opencli.yaml`을 읽는다. [opencli.dev](https://opencli.dev/specification)의 `1.0.0-alpha.16`을 사용한다.

OpenCLI만 쓰면 `frontend.enabled: false`를 지정한다. OpenAPI가 없는 프로젝트에서 웹 화면을 켜면 MFV-076, `enabled`를 생략하면 MFV-058이다. HTTP 인증과 Login 요청 제한은 생략할 수 있다.

### 여러 계약(복합)

HTTP API, 명령, WebSocket 메시지를 한 프로젝트에 함께 두려면 `controller`를 `openapi`, `opencli`, `asyncapi` 가운데 둘 이상의 목록으로 적는다. 하나면 문자열, 둘 이상이면 목록이다. `asyncapi`는 혼자 선언해도 아래의 복합 규칙을 따른다.

```yaml
backend:
  module: example.org/demo
  controller: [openapi, opencli]
  tangdown: ko
```

- app 폴더마다 선언한 계약 가운데 하나 이상을 둔다(한 app이 여럿을 가져도 된다). 선언한 계약마다 그것을 가진 app이 하나 이상 있어야 한다. 어기면 MFV-077이다(명세 폴더를 함께 검사할 때).
- `framework`는 적지 않는다(계약마다 다르다). 적으면 MFV-005다.
- `openapi`가 포함되면 `opencli` 및 `asyncapi`와 함께 웹 화면을 생성할 수 있다. `auth`와 `rate_limit.Login`은 `openapi`가 있을 때 필수다(`auth.type: tongmun`이면 `rate_limit`은 선택). `rate_limit`의 키는 HTTP path를 가진 op여야 한다(FTMFV-001).
- `extends`와 함께 쓰지 않는다. 상속은 `opencli` 하나일 때만 된다.
- 어느 op가 어느 계약으로 나가는지는 features의 `path`가 정한다(features GRAMMAR.md "복합에서의 path").
- `yongl gen`은 백엔드 하나에 다음을 만든다.

  | 생성물 | 내용 |
  |---|---|
  | `cmd/main.go` | `opencli`를 선언하지 않았을 때의 진입점. HTTP 서버와 WebSocket 서버를 한 프로세스에서 띄운다 |
  | `cmd/<info.binary>/main.go` | OpenCLI 계약이 있는 app마다 명령 진입점 하나. SIGINT와 SIGTERM에 업무의 Go context를 취소한다 |
  | `internal/serve/` | 서버를 띄우고 끝내는 패키지. `opencli`가 있으면 TANGDOWN에서 `yongol/serve`로 참조한다 |
  | `internal/api/<app>/`, `internal/service/`, `internal/middleware/`, `tests/<app>/` | OpenAPI 계약이 있는 app의 HTTP 산출물과 Hurl 사본. 계약이 `openapi` 하나일 때와 같다 |
  | `internal/async/`, `internal/async/<app>/`, `internal/service/` | AsyncAPI 서버 문서(`ws`·`wss`)가 있는 app의 WebSocket 산출물(asyncapi GRAMMAR.md "11. 생성되는 코드"). 그 밖의 protocol은 검사만 하고 만들지 않는다. `asyncapi`를 선언하지 않은 프로젝트의 클라이언트 문서(`ws`·`wss`)는 메시지를 읽고 쓰는 코드만 만든다 |

- `opencli`가 있으면 서버는 저절로 뜨지 않는다. 명령 하나의 업무가 `yongol/serve`.`Run`을 불러야 한다. 없으면 OCTGV-002다(opencli GRAMMAR.md "서버를 띄우는 명령").
- `backend.http`, `auth`, `rate_limit`과 앱의 `route_prefix`·`domains`·`roles`는 `Run`이 띄우는 HTTP 서버에 그대로 적용된다. WebSocket 서버에는 `auth`, `route_prefix`·`domains`·`roles`와 `http`의 `body_limit`(프레임 상한)·`trusted_proxies`가 적용되고 `rate_limit`과 `cors`는 적용되지 않는다. `auth`의 토큰 설정은 모든 명령에도 적용되므로 명령이 낸 토큰을 서버가 받는다. `Run`은 비밀 값(`auth.secret_env`)이 32자보다 짧으면 시작하지 않고 실패한다.
- `custom/pkg`의 Go는 `internal/serve`의 `OnHTTP(func(http.Handler) http.Handler)`로 `Run`이 띄우는 HTTP 서버의 핸들러를 감쌀 수 있다. `Run`보다 앞 단계에서 등록한다. 감싼 함수는 브라우저 정책(CORS·CSRF), 라우트, 인증, 본문 상한보다 먼저 돌고, 나중에 등록한 것이 바깥이다. 스스로 답한 요청에는 이 검사들이 적용되지 않으므로 함수가 직접 판정한다. nil을 돌려주면 시작하지 않고 실패한다. 등록하지 않으면 감싸지 않는다. WebSocket 서버와, `internal/serve` 없이 `cmd/main.go`가 직접 띄우는 서버(계약이 `openapi` 하나)에는 없다.

```yaml
apiVersion: yongol/v1
kind: Project
metadata: {name: demo, version: '0.1.0'}
roles: []
backend:
  module: example.org/demo
  controller: opencli
  tangdown: en
frontend:
  enabled: false
```

| 키 | 값 | 기본값·뜻 |
|---|---|---|
| `module` | 문자열, 필수 | 생성 백엔드의 Go import 경로(`github.com/acme/shop` 또는 `local/generated`). 공백·제어 문자·상위 경로는 허용하지 않는다 |
| `tangdown` | `ko` / `en`, 필수 | TANGDOWN 문서(`services/**/*.md`)를 쓴 표면 언어. 문서마다 판별하지 않고 이 값 하나로 모두 읽는다. 없거나 다른 값(대소문자 그대로)이면 MFV-060. 기본값은 없다: 이 키가 없거나 manifest.yaml이 없으면(MFP-001) yongl은 TANGDOWN 문서를 읽지 않는다 |
| `lang` | `go` | 기본 `go`. 다른 값은 지원하지 않는다 |
| `controller` | `openapi` / `opencli` / `asyncapi` / 이들의 목록 | 기본 `openapi`. 목록은 서로 다른 둘 이상(MFV-075) |
| `framework` | `gin` / `cobra` | OpenAPI는 `gin`, OpenCLI는 `cobra`. 생략하면 자동 선택한다. 계약이 여럿이거나 `asyncapi`가 있으면 적지 않는다(MFV-005) |
| `middleware` | 문자열 목록 | 미들웨어 이름(예: OpenAPI securitySchemes 키 `bearerAuth`) |
| `auth` | 맵, OpenAPI에서 필수. AsyncAPI 서버가 `bearer`를 쓰면 필수(AAMFV-001) | 아래 "인증" |
| `rate_limit` | 맵: operationId → 항목, OpenAPI에서 필수(`auth.type: tongmun`이면 선택) | 아래 "rate_limit" |
| `cors` | 맵 | 아래 "CORS" |
| `http` | 맵 | 아래 "HTTP" |
| `ws` | 맵 | 아래 "WebSocket" |
| `observability` | 맵 | 아래 "관측" |
| `security_headers` | 맵 | 아래 "보안 헤더" |
| `error` | 맵 | 아래 "오류 응답" |

생성기는 앱의 `custom/go.mod`에서 의존성, 대체 경로와 제외 버전을 읽고 `custom/go.sum`의 체크섬을 합쳐 `go mod tidy` 전에 적용한다. 생성기 의존성의 대체 경로는 같은 로컬 경로만 허용한다. 명시적 `toolchain`이나 백엔드보다 높은 Go 버전, 서로 다른 체크섬은 생성 오류다. 로컬 대체 경로는 백엔드 기준 상대 경로로 저장한다. 별도 드라이브처럼 상대 경로를 만들 수 없는 배치는 피한다. 외부 디렉터리를 가리킬 수 있으므로 신뢰하는 프로젝트에서만 생성하고 배포 전에 의존성을 검토한다.

### 인증 (`backend.auth`)

OpenAPI 백엔드는 `auth` 블록이 필수다. `type`은 `jwt`나 `tongmun`이다. 아래 표에서 `type`을 뺀 키는 모두 `jwt` 전용이다. `tongmun`은 "통문 인증"을 따른다.

| 키 | 값 | 기본값·뜻 |
|---|---|---|
| `type` | `jwt` / `tongmun` | 필수. 다른 값은 MFV-007 |
| `secret_env` | 환경 변수 이름 `[A-Za-z_][A-Za-z0-9_]*` | 기본 `JWT_SECRET`. 서명 키를 담은 환경 변수 |
| `secret` | — | 쓰지 않는다. 서명 키를 직접 적으면 MFV-008 |
| `user_table` | 문자열, `jwt`에서 필수 | 클레임 원천 DDL 테이블(`users`, `accounts` …). 이 테이블을 정의한 `dbs/<DB 이름>/` 폴더의 DB가 인증 DB다 |
| `claims` | 맵: 필드 이름 → `"열:타입"`, `jwt`에서 하나 이상 | 아래 "클레임" |
| `access_token_ttl` | Go duration | 기본 `15m`. 30분 이하 권장 |
| `refresh_token_ttl` | Go duration | 기본 `168h`. access보다 길게 |
| `detect_reuse_logout_all` | 불 | refresh 토큰 재사용이 보이면 모든 세션을 끊는다 |
| `mode` | `cookie` / `bearer` / `hybrid` | 기본 `bearer`(jwt). 토큰 전송 방식 |
| `cookie` | 맵 | `access_name`, `refresh_name`(문자열, `__Host-`/`__Secure-`로 시작 권장), `same_site`(`Lax`/`Strict`/`None`, 대소문자 그대로, 기본 `Lax`) |
| `csrf` | 맵 | `enabled`(불, 기본 켜짐), `cookie_name`, `header_name`(문자열), `exempt_paths`(문자열 목록), `max_age`(정수, 초) |
| `mfa` | 맵 | 아래 "2단계 인증" |
| `api_key` | 맵 | 아래 "API 키" |
| `oidc` | 맵 | 아래 "외부 로그인" |

Go duration은 `ns`, `us`, `ms`, `s`, `m`, `h` 단위만 있다. `7d`는 안 된다(`168h`로 쓴다).

#### 통문 인증 (`backend.auth.type: tongmun`)

```
backend:
  module: github.com/acme/shop
  tangdown: ko
  controller: [openapi, opencli]   # 또는 openapi
  auth:
    type: tongmun
```

통문 뒤에서 도는 서버의 인증이다. 부른 사람은 요청 헤더로 오고 JWT를 내거나 읽지 않는다.

- `backend.controller`는 `openapi`, `[openapi, opencli]`, `[openapi, opencli, asyncapi]` 중 하나다. 목록 순서는 무관하다. 통문 인증은 HTTP에 적용하며 WebSocket 리스너의 TLS 설정은 별도로 검사한다. 다른 조합은 MFV-007이다.
- `backend.auth`에는 `type`만 적는다. 다른 키는 값이 비어 있어도 MFV-007이다. `frontend.auth`와 app 블록의 `auth_mode`, `roles`도 적지 않는다.
- `user_table`, `claims`, `rate_limit`의 의무(MFV-011, MFV-012, MFV-023, MFV-024)는 이 `type`에만 없다. `rate_limit`은 적을 수 있고, 적은 항목은 그대로 검사한다.
- 모든 operation은 헤더 `X-Tongmun-Email`을 필수 문자열로 선언하고 `security: []`를 적는다. 어기면 OAMFV-001이다(openapi GRAMMAR.md "통문 인증의 operation").
- features에는 `public: true`를 적는다. 이 설정은 작업별 JWT 검사를 끈다. 통문 헤더 검사는 모든 HTTP 작업에 적용된다.
- 서버는 요청 본문을 읽기 전에 `X-Tongmun-Email`이 하나인지, 공백이나 표시 이름이 없는 ASCII 전자우편 주소인지 확인한다. `X-Tongmun-Services`를 선언한 작업에는 이 헤더도 빈 값 없이 하나만 있어야 한다. 어기면 `401`과 `Cache-Control: no-store`로 응답한다. 서비스 목록의 형식과 내용은 업무가 검사한다.

**남는 위험**  헤더만으로는 요청을 보낸 쪽이 통문인지 확인할 수 없다. 서버에 직접 닿는 사람은 다른 사용자의 전자우편을 적어 요청할 수 있다. 통문만 업무 포트에 접근할 수 있도록 네트워크를 격리하고, 통문은 외부에서 받은 두 헤더를 버린 뒤 인증과 접근 권한 확인을 마친 값만 넣어야 한다. 생성기는 배포 환경의 격리 여부를 검증하지 않는다. 서버가 따로 제공하는 `/health`에는 인증 검사가 없다.

#### 클레임

```
claims:
  ID: id:int64          # 필드 이름(Go 공개 식별자): 열 이름(JSON 키):타입
  Email: email:string
  Role: role:string
```

- 왼쪽은 생성되는 `UserClaim` 구조체 필드 이름이다. 대문자로 시작하는 Go 식별자.
- 오른쪽은 `열:타입` 한 문자열이다. 열 이름은 `user_table`의 열이자 JWT JSON 키다. `:`는 정확히 하나(`id:int64:pk`, `:int64`는 MFP-008).
- 타입: `string`, `int64`, `int32`, `bool`, `uuid`, `[]string`. 타입 생략(`ID: id`)은 MFV-013.
- 이름이 뜻을 가진 필드: `ID`(사용자 키, 2FA·감사 로그가 읽는다. 선언 권장), `Role`(단일 역할, `string`), `Roles`(다중 역할, `[]string`), `Email`(2FA 계정 표시).
- 역할 어휘(`Role`·`Roles`에 들어갈 값)는 `backend.auth` 아래가 아니라 manifest 루트 `roles:`가 SSOT다(위 "roles"). 옛 `backend.auth.roles`는 없앤 키라 MFP-003이다.
- 열 이름으로 `typ`, `jti`, `iat`, `exp`, `nbf`는 쓸 수 없다(런타임 예약). 2단계 인증을 켜면 `amr`도 쓸 수 없다(MFV-014).

#### API 키 (`backend.auth.api_key`)

사용자가 만들어 프로그램에 쥐여 주는 키다. 블록이 없으면 키를 받지 않는다.

```
api_key:
  prefix: shop_
  table: api_keys
```

| 키 | 값 | 기본값·뜻 |
|---|---|---|
| `prefix` | `^[a-z][a-z0-9]*_$`, 필수 | 키의 앞글자(MFV-081). 키는 접두어와 소문자 16진수 64자다. 바꾸면 이전 키는 모두 401이 된다 |
| `table` | 문자열, 필수 | 키를 담는 DDL 테이블(MFV-082). `user_table`과 같은 DB에 있고 그 DB 폴더에 `sqlc.yaml`이 있어야 한다(PGMFV-005) |

클레임 `ID`가 있어야 하고, 클레임의 키가 `scopes`나 `api-key-id`와 겹치면 안 된다(MFV-083). 테이블에는 다음 열이 있어야 한다(PGMFV-006). 다른 열은 자유롭게 더한다. 키 원문을 담는 열은 두지 않는다.

```sql
CREATE TABLE api_keys (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id),
    key_hash   TEXT NOT NULL UNIQUE, -- @sensitive
    scopes     TEXT[] NOT NULL DEFAULT '{}',
    expires_at TIMESTAMPTZ, -- @nullable
    revoked_at TIMESTAMPTZ -- @nullable
);
```

- 키를 받는 곳은 계약이 정한다. OpenAPI는 `type: apiKey` 스킴이나 `bearerFormat`에 접두어를 적은 `http` `bearer` 스킴을 적은 operation(openapi GRAMMAR.md "보안"), AsyncAPI는 `httpApiKey` 스킴을 적은 서버다. `bearer` 스킴으로 적지 않으면 `Authorization` 헤더로는 받지 않는다.
- 키 헤더가 있으면 키만으로 정한다. 꼴이 틀리거나, 모르거나, 만료됐거나, 폐기된 키는 모두 같은 401이고 토큰으로 넘어가지 않는다. 계약이 적은 권한이나 app의 `roles`가 모자라면 403, DB에 닿지 못하면 503이고 서버 기록에 까닭이 남는다. cookie·hybrid 방식에서 키로 정하는 요청은 CSRF 검사를 받지 않는다.
- 조회는 생성 코드가 한다. `맥락["current-claim"]`에 키 주인의 클레임(요청 때의 DB 값, `sid`는 없음)과 `api-key-id`, `scopes`를 싣는다.
- 토큰으로 온 요청에는 `scopes`가 없어서 "권한이 목록에 없음"이 참이 된다. 둘 다 받는 op의 업무가 `scopes`로 막을 때는 "`api-key-id`가 있음"과 함께 본다.
- 사용자를 정지하거나 탈퇴시키는 업무는 그 사용자의 키도 함께 폐기한다. 조회는 사용자의 상태를 보지 않는다.

사용자 패키지 `internal/apikey`가 있으면 `gen`이 거부한다(생성 패키지와 같은 이름).

발급은 `yongol/apikey`.`New`로 한다. `hash`만 저장하고 `key`는 응답에 한 번 싣는다. 응답에는 `Cache-Control: no-store`를 싣는 것이 좋다.

```
- `IssueKey` 를 한다면
  1. `키`.`New` 해서 {key: 맥락["key"], hash: 맥락["hash"]} 에 쓴다
  2. {user-id: 맥락["current-claim"]["id"], key-hash: 맥락["hash"], scopes: 맥락["request"]["scopes"]} 로 `모델`.`APIKeyCreate` 해서 {result: 맥락["created"]} 에 쓴다
  3. `저장 확인` 이 아니면 {code: 404, message: "Not found"} 로 `error`.`Response` 한다
  4. {id: 맥락["created"]["id"], key: 맥락["key"]} 로 `response`.`JSON` 한다
```

폐기는 `revoked_at`을 채우는 쿼리다(`UPDATE api_keys SET revoked_at = now() WHERE id = @id AND user_id = @user_id AND revoked_at IS NULL`). 다음 요청부터 401이다. 이미 열린 WebSocket 연결은 닫히지 않는다.

#### 프로젝트가 찾는 키

키를 담는 표가 위의 꼴과 다르거나 발급을 따로 하면 `api_key`를 적지 않는다. OpenAPI에 접두어를 적은 `bearer` 스킴(openapi GRAMMAR.md "보안")이 있으면 생성 서버는 키의 꼴을 확인하고 SHA-256을 구한 뒤, 사용자 패키지가 넣은 함수로 키를 찾는다. 본문은 그다음에 읽는다. `backend.auth`는 그대로 필요하다.

```go
package broker

import "<backend.module>/internal/apikey"

func init() { apikey.Lookup = lookup }

// hash는 접두어를 포함한 키 전체의 SHA-256(소문자 16진수)이다.
func lookup(ctx context.Context, hash string) (map[string]any, error)
```

- 돌려준 맵이 `맥락["current-claim"]`이 된다. 키는 kebab-case로 적는다. TANGDOWN이 읽을 수 있는 것은 `api-key-id`, `scopes`와 `claims`에 선언한 것이다. OpenAPI에 권한을 적었으면 `scopes`(`[]string`)와 견준다.
- 모르거나 끊기거나 만료된 키는 `nil, nil`이고 401이다. 오류는 503이고 서버 기록에 남으므로 비밀을 담지 않는다.
- 요청 하나에 한 번 부른다. 꼴이 틀린 키로는 부르지 않는다.
- 업무가 참조하는 패키지여야 서버에 들어간다. 넣은 함수가 없으면 서버는 시작하지 않는다.
- `yongol/apikey`는 쓸 수 없다. 사용자 패키지 `internal/apikey`가 있으면 `gen`이 거부한다. WebSocket 서버는 이 키를 받지 않는다(AsyncAPI의 `bearer`는 언제나 JWT다).

#### 2단계 인증 (`backend.auth.mfa`)

인증 앱(TOTP)으로 로그인을 두 단계로 나눈다. 정책은 이 블록이 정하고, API와 업무와 표는 프로젝트가 적는다. 업무는 내장 참조 `yongol/mfa`의 do를 부른다(tangdown GRAMMAR.md).

`gen`은 다음 경우에 거부한다. 보호되는 것처럼 보이기만 하는 서버를 만들지 않는다.

- `backend.controller`에 `openapi`가 없다. 제한 토큰은 HTTP 요청으로 오간다.
- `Next`·`Start`·`Confirm`·`Verify`·`UseBackupCode` 가운데 어느 업무도 부르지 않는 것이 있다(TGMFV-005).
- 데이터베이스가 없다.
- 사용자 패키지 `internal/mfa`가 있다(생성 패키지와 같은 이름).

블록이 있으면 켜진다(`enabled: false`로 끌 수 있다). 꺼져 있으면 아래 값은 검사하지 않는다.

| 키 | 값 | 기본값·뜻 |
|---|---|---|
| `enabled` | 불 | 블록이 있으면 켜짐 |
| `issuer` | 문자열 | 인증 앱에 보이는 발급자 이름. 없으면 `metadata.title`(없으면 `name`) |
| `required_roles` | 문자열 목록 | 2FA를 강제할 역할. 루트 `roles`에 선언한 역할 id, 또는 예약 역할 `signed`(로그인한 모든 사용자)·`admin`. 옛 `"*"`는 받지 않고(`signed`로), `guest`는 로그인하지 않으므로 안 된다(MFV-031) |
| `encrypt_key_env` | 환경 변수 이름, 필수 | 비밀을 암호화하는 열쇠가 든 환경 변수. 값은 64자리 hex(32바이트) |
| `encrypt_key_previous_env` | 환경 변수 이름 | 열쇠를 바꾸는 동안의 이전 열쇠. 값의 꼴은 같다 |
| `pending_ttl` | Go duration | 기본 `5m`(15분 이하 권장) |
| `setup_ttl` | Go duration | 기본 `10m`(15분 이하 권장) |
| `max_attempts` | 정수 ≥ 0 | 잠그기 전까지의 시도 횟수. 없거나 0이면 5(무제한이 아니다) |
| `lockout` | Go duration | 잠금 시간. 기본 `15m` |
| `backup_codes` | 정수 0 또는 1..20 | 복구 코드 개수. 없거나 0이면 10 |
| `issue_refresh` | 불 | 2FA 통과 뒤 refresh 토큰 발급. 발급은 업무가 한다. 적으면 2단계를 마치는 업무의 `RefreshToken` 호출과 맞는지 본다(TGMFV-006) |
| `user_id_claim` / `role_claim` / `account_claim` | 클레임 키(열 이름) | 기본은 `ID` / `Role`·`Roles` / `Email` 클레임의 키. `Role`과 `Roles`를 둘 다 선언했으면 둘 다 본다(어느 쪽에 필수 역할이 있어도 2단계가 필요하고, do에 넘기는 `claims`에도 둘 다 싣는다). `role_claim`을 적으면 그것만 본다 |

**토큰.** 비밀번호만 확인한 로그인은 제한 토큰을 받는다. 종류는 JWT `typ`에 실린다.

| 종류 | 받는 op(OpenAPI `x-yongol-token-type`) | 수명 |
|---|---|---|
| `mfa_pending` | 코드나 복구 코드로 로그인을 마치는 op | `pending_ttl` |
| `mfa_setup` | 인증 앱을 등록하는 op. access 토큰도 받는다(이미 로그인한 사용자의 등록) | `setup_ttl` |
| access | 그 밖의 모든 op | `access_token_ttl` |

- 종류가 다르면 401이다. 공개 op에 온 제한 토큰은 토큰이 없는 것으로 본다.
- 제한 토큰은 `mode`와 상관없이 `Authorization: Bearer`로만 받는다.
- 제한 토큰의 수명은 `access_token_ttl`보다 길어지지 않는다. 짧은 쪽이 적용된다.
- 2단계를 마친 토큰에는 `amr: ["mfa"]`가 실린다. refresh로 바꾼 access에도 남는다.
- `required_roles`인 사용자의 access 토큰에 이 표시가 없으면 403 `{"code": "mfa_required"}`다. `mfa_setup` op는 예외다. WebSocket(AsyncAPI) 접속은 표시가 없는 토큰과 제한 토큰을 업그레이드 전에 401로 거절한다.
- `session_checks: ["*"]`는 제한 토큰으로 온 요청을 건너뛴다. 아직 세션이 없다. op 이름을 직접 적으면 건너뛰지 않는다.
- `amr`은 JWT에만 있다. API 키로 온 요청은 API 키 쪽이 따로 판정하고 이 검사를 받지 않는다. 필수 역할인 사용자의 키도 키만으로 통한다. 2단계를 거쳐야 하는 op의 `security`에는 `apiKey` 스킴을 적지 않는다. `mfa_pending`·`mfa_setup` op에도 적지 않는다. 적으면 키가 제한 토큰을 대신한다.

**열쇠.** 서버는 시작할 때 두 환경 변수를 확인하고, 없거나 꼴이 틀리면 시작하지 않는다.

- 열쇠를 바꿀 때는 새 값을 `encrypt_key_env`에, 옛 값을 `encrypt_key_previous_env`에 둔다. 새 열쇠로 풀리지 않는 비밀은 이전 열쇠로 푼다. 복구 코드도 두 열쇠로 찾는다.
- 옛 비밀을 새 열쇠로 다시 암호화하지는 않는다. 이전 열쇠를 없애면 그 열쇠로 등록한 사용자는 코드가 맞아도 로그인할 수 없으므로 다시 등록해야 한다.
- 열쇠는 `backend.module` 이름과 섞어 쓴다. 모듈 이름을 바꾸면 저장한 비밀과 복구 코드를 쓸 수 없다.

**표와 쿼리.** 표 이름과 열 이름은 자유다. 쿼리는 이름, 종류(`:one`·`:exec`), 매개변수 이름이 정해져 있고 아홉 개가 모두 있어야 한다(TGMOV-012). `MfaEnabled`는 불 하나를 돌려준다. 다른 것을 돌려주면 do가 오류로 멈춘다. 아래를 옮겨 쓴다. `user_id`의 타입은 사용자 키에 맞춘다(`UUID`면 `MfaBackupReplace`의 `::BIGINT`도 `::UUID`로).

```sql
CREATE TABLE user_mfa (
    user_id BIGINT PRIMARY KEY REFERENCES users(id),
    secret_enc VARCHAR(255) NOT NULL, -- @sensitive
    confirmed_at TIMESTAMPTZ, -- @nullable
    last_used_step BIGINT NOT NULL DEFAULT 0,
    failed_attempts INTEGER NOT NULL DEFAULT 0,
    locked_until TIMESTAMPTZ, -- @nullable
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE mfa_backup_codes (
    user_id BIGINT NOT NULL REFERENCES users(id),
    code_hash VARCHAR(64) NOT NULL, -- @sensitive
    used_at TIMESTAMPTZ, -- @nullable
    PRIMARY KEY (user_id, code_hash)
);
```

```sql
-- name: MfaStart :one
-- +allow-sensitive
INSERT INTO user_mfa (user_id, secret_enc) VALUES (@user_id, @secret_enc)
ON CONFLICT (user_id) DO UPDATE SET secret_enc = EXCLUDED.secret_enc, last_used_step = 0, created_at = NOW()
WHERE user_mfa.confirmed_at IS NULL
RETURNING user_id;

-- name: MfaPending :one
-- +allow-sensitive
SELECT secret_enc, last_used_step FROM user_mfa
WHERE user_id = @user_id AND confirmed_at IS NULL AND created_at > NOW() - CAST(@setup_seconds AS BIGINT) * INTERVAL '1 second';

-- name: MfaConfirm :one
UPDATE user_mfa SET confirmed_at = NOW(), last_used_step = @step
WHERE user_id = @user_id AND confirmed_at IS NULL AND secret_enc = @secret_enc
RETURNING user_id;

-- name: MfaAttempt :one
-- +allow-sensitive
UPDATE user_mfa SET
    failed_attempts = CASE WHEN failed_attempts >= @max_attempts::INTEGER THEN 1 ELSE failed_attempts + 1 END,
    locked_until = CASE WHEN failed_attempts + 1 = @max_attempts::INTEGER OR @max_attempts::INTEGER = 1
        THEN NOW() + CAST(@lockout_seconds AS BIGINT) * INTERVAL '1 second' END
WHERE user_id = @user_id AND confirmed_at IS NOT NULL AND (locked_until IS NULL OR locked_until <= NOW())
RETURNING secret_enc, last_used_step;

-- name: MfaPass :one
UPDATE user_mfa SET last_used_step = @step, failed_attempts = 0, locked_until = NULL
WHERE user_id = @user_id AND confirmed_at IS NOT NULL AND last_used_step < @step
RETURNING user_id;

-- name: MfaBackupReplace :exec
WITH gone AS (DELETE FROM mfa_backup_codes WHERE mfa_backup_codes.user_id = @user_id::BIGINT)
INSERT INTO mfa_backup_codes (user_id, code_hash) SELECT @user_id::BIGINT, unnest(@code_hashes::TEXT[]);

-- name: MfaBackupUse :one
WITH used AS (
    UPDATE mfa_backup_codes AS b SET used_at = NOW()
    WHERE b.user_id = @user_id AND b.code_hash = ANY(@code_hashes::TEXT[]) AND b.used_at IS NULL
    RETURNING b.user_id
)
UPDATE user_mfa AS m SET failed_attempts = 0, locked_until = NULL FROM used WHERE m.user_id = used.user_id
RETURNING m.user_id;

-- name: MfaEnabled :one
SELECT EXISTS (SELECT 1 FROM user_mfa WHERE user_id = @user_id AND confirmed_at IS NOT NULL) AS enabled;

-- name: MfaRemove :exec
WITH codes AS (DELETE FROM mfa_backup_codes AS b WHERE b.user_id = @user_id)
DELETE FROM user_mfa AS m WHERE m.user_id = @user_id;
```

- `MfaAttempt`는 코드를 보기 전에 시도를 센다. 동시에 여러 번 보내도 상한을 넘지 못한다.
- `MfaPass`는 같은 코드를 두 번 받지 않는다. `MfaBackupUse`는 복구 코드를 한 번만 쓴다.
- 비밀은 암호문으로, 복구 코드는 해시로만 저장한다.

**트랜잭션.** `Verify`나 `UseBackupCode`를 부르는 업무는 트랜잭션에서 돌지 않는다. 틀린 코드를 거절하면서 되돌리면 시도 횟수도 지워져 잠기지 않기 때문이다. 이런 업무의 다른 쓰기는 하나씩 확정된다. `Start`·`Confirm`·`RegenerateBackupCodes`·`Disable`은 쓰기로 세어 트랜잭션에서 돈다.

**남는 위험.** 생성기가 막지 못하므로 프로젝트가 살핀다.

- 필수 역할이 아닌데 스스로 2단계를 켠 사용자는, 토큰을 내는 로그인 업무가 `Next`를 부르지 않으면 비밀번호만으로 들어온다. 검사는 아무 업무도 `Next`를 부르지 않을 때만 알린다.
- 외부 로그인(OIDC)의 콜백도 로그인이다. access 토큰을 내기 전에 `Next`를 부른다.
- 2단계를 끄고 다시 배포하면 이미 나간 제한 토큰이 만료될 때까지 access 토큰으로 통한다. 끄기 전에 `pending_ttl`과 `setup_ttl`만큼 로그인을 멈추거나 `secret_env`의 값을 바꾼다.
- 비밀번호를 아는 사람은 틀린 코드를 거듭 보내 그 사용자의 2단계를 `lockout` 동안 잠글 수 있다. 로그인 op에 `rate_limit`을 둔다.
- 필수 역할인데 아직 등록하지 않은 사용자의 비밀번호를 훔친 사람은 자기 인증 앱을 먼저 등록할 수 있다.

#### 외부 로그인 (`backend.auth.oidc`)

OpenID Connect 제공자 하나로 로그인한다(인가 코드 흐름, PKCE S256, state, nonce). `openapi` 계약이 있어야 한다(MFV-086). 블록이 있으면 TANGDOWN이 내장 참조 `yongol/oidc`를 쓸 수 있다.

```yaml
backend:
  auth:
    oidc:
      issuer: https://accounts.google.com
      client_id_env: OIDC_CLIENT_ID
      client_secret_env: OIDC_CLIENT_SECRET
      redirect_url_env: OIDC_REDIRECT_URL
      allowed_emails_env: OIDC_ALLOWED_EMAILS
```

| 키 | 값 |
|---|---|
| `issuer` | 제공자의 발급자 주소. discovery 문서에 적힌 글자 그대로의 `https` 주소이고 사용자 정보·query·fragment가 없다. `http`는 루프백 호스트만(로컬 시험용) |
| `client_id_env`, `client_secret_env` | 제공자에 등록한 클라이언트의 ID와 비밀을 담은 환경 변수의 이름 |
| `redirect_url_env` | 콜백의 절대 주소를 담은 환경 변수의 이름. 제공자에 등록한 주소와 글자까지 같아야 한다 |
| `allowed_emails_env` | 로그인할 수 있는 이메일을 쉼표로 이어 담은 환경 변수의 이름 |

- 다섯 키는 모두 필수이고 기본값이 없다(MFV-084). 이름 꼴이 아닌 값은 MFV-085다.
- 실행할 때 클라이언트 ID·비밀·콜백 주소가 비어 있으면 서버가 시작하지 않는다. **허용 이메일이 비어 있으면 서버는 뜨고 외부 로그인은 모두 거절한다.** 이메일은 ASCII 글자만 대소문자를 가리지 않고 비교한다. 도메인 단위 허용은 없다.
- 제공자가 꺼져 있어도 서버는 뜬다. 제공자의 설정은 처음 로그인할 때 읽고, 실패하면 다음 로그인 때 다시 읽는다.

| do | in | out |
|---|---|---|
| `Start` | 없음 | `location`: 브라우저를 보낼 제공자의 주소 |
| `Finish` | `code`, `state`: 제공자가 콜백에 실어 보낸 값 | `identity`: `issuer`, `subject`, `email`, `name` |

```
1. `외부`.`Start` 해서 {location: 맥락["location"]} 에 쓴다
2. {location: 맥락["location"]} 로 `응답`.`Redirect` 한다
```
```
1. {code: 맥락["request"]["code"], state: 맥락["request"]["state"]} 로 `외부`.`Finish` 해서 {identity: 맥락["who"]} 에 쓴다
```

- 시작과 콜백은 OpenAPI에 적는 보통의 공개 op다(`security: []`). 시작은 302와 502, 콜백은 성공 응답과 401·502를 선언한다. 콜백의 `code`와 `state`는 필수로 적지 않는다: 사용자가 취소하면 제공자가 `code` 없이 돌려보내고, 이때도 401로 답한다.
- `rate_limit`의 `Login`이 필수이므로 외부 로그인만 쓰면 시작 op의 이름을 `Login`으로 한다. 콜백도 `rate_limit`에 적기를 권한다.
- `Finish`가 통과시키는 것은 서명·`iss`·`aud`·`exp`·`nonce`가 맞고 `email_verified`가 JSON `true`이며 이메일이 허용 목록에 있는 로그인뿐이다. 거절은 까닭을 가리지 않고 같은 401이고, 까닭은 서버 기록에만 남는다. 제공자의 장애(응답 없음, 5xx, 토큰 주소의 429, 서명 키를 읽지 못함)는 502다.
- 블록이 있으면 HTTP 서버의 접근 기록에 주소의 query를 남기지 않는다(콜백의 query에 `code`가 있다). 앞에 둔 프록시의 기록은 따로 막는다.
- 진행 중인 로그인은 봉인한 쿠키 `__Host-oidc`에 10분 동안 둔다. 두 do가 직접 쓰고 지우므로 업무나 OpenAPI에 적지 않는다.
- 계정은 `(issuer, subject)`로 찾는다. 이메일은 바뀔 수 있으므로 식별자로 쓰지 않고, 이메일이 같은 기존 계정에 자동으로 잇지 않는다. 신원을 담는 테이블과 쿼리는 프로젝트가 정한다.
- 쓰기 쿼리를 부르는 op에서 `Finish`를 쓰면 제공자의 답을 기다리는 동안 트랜잭션이 열려 있다.
- 사용자 패키지 `internal/oidc`가 있으면 `gen`이 거부한다(생성 패키지와 같은 이름).

### rate_limit

OpenAPI에서 키는 operationId다(어느 app의 features op여야 한다, 대소문자 구분: FTMFV-001). `auth.type: jwt`면 `Login` 항목은 필수다. `tongmun`이면 `rate_limit` 자체가 선택이다.

| 키 | 값 | 뜻 |
|---|---|---|
| `rate` | 정수 ≥ 1 | 기간당 요청 수 |
| `period` | Go duration | 기간 |
| `key` | `ip` | 기본 `ip`. 다른 값은 없다 |

클라이언트 IP로 세므로 프록시 뒤라면 `http.trusted_proxies`를 함께 쓴다.

### CORS (`backend.cors`, `<app>.cors`)

생성기는 `backend.cors.enabled: true`일 때만 CORS 미들웨어를 만든다. 설정만 쓰고 `enabled`를 빼면 블록 전체가 버려진다.

| 키 | 값 |
|---|---|
| `enabled` | 불(기본 꺼짐) |
| `allow_origins`, `allow_methods`, `allow_headers`, `expose_headers` | 문자열 목록 |
| `allow_credentials` | 불. `allow_origins`에 `"*"`가 있으면 `true`로 쓸 수 없다 |
| `max_age` | Go duration 문자열(`"12h"`). 정수는 MFP-004 |

### HTTP (`backend.http`)

| 키 | 값 | 기본값·뜻 |
|---|---|---|
| `port` | 정수 1..65535 | 기본 8080(0도 기본) |
| `body_limit`, `multipart_limit`, `header_limit` | 크기 문자열 | 바이트 수 또는 수+`B`/`KB`/`MB`/`GB`/`TB`/`KiB`/`MiB`/`GiB`/`TiB`(대소문자 무관) |
| `trusted_proxies` | 문자열 목록 | IP 또는 CIDR |
| `overrides` | 맵: operationId → `{body_limit, multipart_limit}` | 작업별 크기 한도. HTTP 요청에만 적용되고 WebSocket 프레임에는 적용되지 않는다 |
| `tls` | 맵 | 있으면 HTTPS로만 연다. 아래 "TLS" |

생성된 Gin 서버는 본문 8 MiB, 멀티파트 요청 전체 32 MiB, 헤더 1 MiB를 기본으로 한다. 본문 한도만 지정하면 멀티파트에도 적용한다. 작업별로 지정한 값이 우선이다. 초과 시 본문은 413, 헤더는 431이다. 헤더 읽기 10초, 요청 읽기 2분, 유휴 90초 제한을 둔다. 인증과 횟수 제한은 본문을 읽기 전에 한다(openapi GRAMMAR.md "요청을 처리하는 순서"). 요청 제한 저장소가 오류를 반환하면 503으로 중단한다.

JSON 본문은 풀면 수십 배로 커진다(1 MiB가 60 MiB 남짓까지). 그래서 본문을 가진 요청은 프로세스 하나의 메모리 자리를 나눠 쓴다. 설정은 없고 본문 한도에서 정해진다.

| 자리 | 크기 | 차지하는 만큼 |
|---|---|---|
| 받은 본문 | 8 MiB + 가장 큰 한도 | 도착한 만큼 |
| 푼 값 | 32 MiB + `body_limit`의 4배 | 본문의 길이와 구조(객체, 배열, 쉼표의 수)로 어림한 크기. 전체보다 크면 혼자 쓴다 |

- 자리는 답할 때까지 쥔다. 자리가 없으면 5초까지 기다리고, 그래도 없으면 503과 `Retry-After`다. 연결이 끊기면 기다림을 그만둔다.
- 본문이 없는 요청과 `requestBody`가 없는 operation은 자리를 쓰지 않는다. 오래 기다리는 GET이 다른 요청을 막지 않는다.
- 본문은 10초에 64 KiB마다 1초를 더한 시간(2분까지) 안에 와야 한다. 늦으면 400이다.
- 한도를 키우면 메모리도 함께 늘린다. 컨테이너에 메모리 상한이 있으면 배포에서 Go의 표준 환경 변수 `GOMEMLIMIT`을 그보다 낮게 적는다.

`backend.auth.mode`가 cookie·hybrid이고 CSRF가 활성화된 경우 HTTPS로 GET 또는 HEAD를 먼저 요청한다. 브라우저는 발급된 `__Host-csrf` 쿠키의 값을 `X-CSRF-Token` 헤더에도 넣는다. GET·HEAD·OPTIONS 및 `exempt_paths`에 지정한 전체 경로와 정확히 일치하는 요청 외에는 쿠키와 헤더가 모두 있어야 하며 값이 다르면 403이다. hybrid에서는 Bearer 요청에도 적용한다. 이름은 `cookie_name`과 `header_name`으로 바꿀 수 있으며 쿠키에는 Secure와 Path=/가 적용된다. `max_age`는 브라우저 쿠키의 수명이다. 서로 다른 출처에서 호출하면 CORS 허용 헤더도 확인한다.

### WebSocket (`backend.ws`)

AsyncAPI 서버 문서(`protocol: ws`/`wss`)의 WebSocket 리스너다. HTTP 서버와 따로 연다.

| 키 | 값 | 기본값·뜻 |
|---|---|---|
| `port` | 정수 1..65535, 필수 | 기본값이 없다. HTTP 서버의 포트와 다르다(MFV-080). 실행할 때 환경 변수 `BACKEND_WS_PORT`로 바꿀 수 있다 |
| `tls` | 맵 | 있으면 `wss`로만 연다. 아래 "TLS" |

`asyncapi`를 선언하지 않고 `ws`를 적으면 MFV-080이다. 프레임 크기의 상한은 `http.body_limit`을 함께 쓴다(기본 8 MiB). protocol이 `wss`면 `tls`를 적고 `ws`면 적지 않는다(AAMFV-001).

### TLS (`backend.http.tls`, `backend.ws.tls`)

| 키 | 값 |
|---|---|
| `cert_env` | 서버 인증서(PEM) 파일의 경로를 담은 환경 변수의 이름. 필수 |
| `key_env` | 그 개인 키(PEM) 파일의 경로를 담은 환경 변수의 이름. 필수 |
| `client_ca_env` | 클라이언트 인증서를 발급한 CA(PEM) 파일의 경로를 담은 환경 변수의 이름. 적으면 클라이언트 인증서를 이 CA로 확인한다(상호 TLS) |

- 경로나 키를 manifest에 적지 않는다. 환경 변수 이름 꼴이 아니면 MFV-079이고, 메시지는 적힌 값을 되풀이하지 않는다.
- `cert_env`나 `key_env`가 없거나, `client_ca_env`를 빈 값으로 적거나, 그 서버를 여는 계약을 선언하지 않았으면 MFV-078이다.
- 최소 버전은 TLS 1.3이다. 바꾸는 키는 없다.
- TLS를 적은 서버는 평문으로 내려가지 않는다. 실행할 때 환경 변수가 비었거나 파일을 읽지 못하면 시작하지 않고 실패한다. 예외는 프로젝트가 `serve.OnListen`에서 직접 고른 루프백 `ws` 하나다(asyncapi GRAMMAR.md "프로젝트가 정하는 접속").
- `http.tls.client_ca_env`를 적으면 모든 HTTP 요청에 클라이언트 인증서가 있어야 한다. WebSocket은 AsyncAPI 서버의 `security`를 따른다: `X509`뿐이면 인증서가 있어야 하고, `bearer`도 있으면 인증서 없이 토큰으로 접속할 수 있다.
- 모든 app이 `ws.port` 하나와 그 TLS 설정을 함께 쓴다. `X509`를 쓰는 app이 하나도 없는데 `ws.tls.client_ca_env`를 적으면 모든 접속에 인증서를 요구한다. `X509` app이 하나라도 있으면 app마다 자기 `security`만 본다. 그래서 `bearer`만 쓰는 app에 `X509` app을 더하면 `bearer` app에는 인증서 없이도 토큰으로 접속할 수 있게 된다.

```yaml
backend:
  controller: [opencli, asyncapi]
  ws:
    port: 8443
    tls: {cert_env: WS_TLS_CERT, key_env: WS_TLS_KEY, client_ca_env: WS_CLIENT_CA}
```

### 관측 (`backend.observability`)

- `metrics`: `enabled`(불, 기본 켜짐), `path`(`/`로 시작, 기본 `/metrics`), `buckets`(양수 증가 숫자 목록).
- `tracing`: `enabled`(불, 기본 꺼짐, 켜려면 `true`), `service_name`(문자열), `exporter`(`otlp`/`stdout`/`noop`), `otlp_endpoint`(문자열), `sample_rate`(0..1, 기본 1.0), `wrap_calls`(불).

### 보안 헤더 (`backend.security_headers`)

| 키 | 값 |
|---|---|
| `enabled` | 불(기본 켜짐) |
| `profile` | `production` / `dev` / `api` |
| `hsts` | `max_age`(정수, 초. 15552000 이상 권장), `include_subdomains`(불), `preload`(불) |
| `csp` | `enabled`(불), `report_only`(불), `directives`(맵: 지시어 이름 → 문자열 목록, 예 `default-src: ["'self'"]`) |
| `x_frame_options` | `DENY` / `SAMEORIGIN` |
| `referrer_policy` | 문자열. 생략하면 `no-referrer`, `backend.auth.type: tongmun`이면 `same-origin`(`no-referrer`에서는 브라우저가 동일 출처 form POST에도 `Origin: null`을 보내 통문이 거절한다) |
| `permissions_policy` | 맵: 기능 이름 → 문자열 목록(예 `camera: []`) |

기본 응답은 `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`를 보낸다. 통문 위임 인증에서는 `Referrer-Policy: same-origin`이 기본이고 명시한 정책이 있으면 그 값을 따른다. production은 별도 HSTS 설정이 없으면 1년을 적용한다. dev·api는 HSTS 명시 시에만 적용한다. CSP는 블록이 있을 때 적용하고 지시어가 비면 `default-src 'none'`을 사용한다.

### 오류 응답 (`backend.error`)

`request_id`(`trust_upstream`: 불, `header`: 문자열), `default_locale`(문자열), `expose_internal_error`(불).

### 데이터베이스 (manifest에 없다)

데이터베이스는 manifest에 선언하지 않는다. 명세 폴더의 `dbs/` 아래 폴더 하나가 DB 하나이고, 폴더 이름이 DB 이름이다. `default` 같은 기본 DB도, DDL 폴더를 바꾸는 키도 없다.

```
dbs/
└── main/                      # DB "main"
    ├── users.sql              # 그 DB의 DDL (바로 아래 *.sql)
    ├── sqlc.yaml              # 그 DB의 sqlc 설정(yongl gen)
    └── models/
        └── account/users.sql  # 그 DB의 쿼리(models/<featureId>/*.sql)
```

- 방언은 PostgreSQL 하나뿐이라 DB별로 적을 것이 없다. 예전 키 `backend.databases`(`dialect`, `dir`, `default`)는 없어졌다. 쓰면 MFP-003이고 `dbs/<이름>/` 폴더로 옮기라는 안내가 붙는다.
- 쿼리는 자기가 놓인 DB 폴더의 DB에 붙는다. 그래서 쿼리 이름과 TANGDOWN의 Model 이름(`yongol/model`.`<쿼리 이름>`)에 DB 별칭이 없고, 쿼리 이름은 모든 DB를 통틀어 유일하다(MOV-001).
- 인증 DB: `auth.user_table`은 그 테이블을 정의한 DDL 폴더의 DB에 있다. 내장 백엔드 테이블(refresh 토큰 저장소, outbox 등)도 그 DB에 둔다(인증 쓰기와 같은 트랜잭션, outbox의 원자성). 지금 생성기는 이 테이블들을 만들지 않으므로 이것은 배치 규칙이다.
- `yongl check`는 DB 여럿을 읽고 검사하지만, `yongl gen`은 아직 DB 하나만 생성한다(둘 이상이면 PGV-006).
- 접속 정보(DATABASE_URL, 읽기 복제본)는 런타임 설정이라 여기 쓰지 않는다.

## frontend

| 키 | 값 | 기본값·뜻 |
|---|---|---|
| `enabled` | 불, 필수 | `true`면 OpenAPI 앱마다 프런트엔드를 만든다. 해당 앱에 `style.css`와 `frontend/*.html` 페이지가 하나 이상 필요하다(STMFV-004). 복합 프로젝트에서 OpenAPI 계약이 없는 앱은 제외한다. `false`면 Style·STML을 읽지 않는다. 생략하면 MFV-058 |
| `lang` | `typescript` | `enabled: true`면 필수(비면 MFV-059) |
| `framework` | `react` | `enabled: true`면 필수(비면 MFV-059) |
| `bundler` | `vite` | 비우면 `vite` |
| `name` | 문자열 | 프런트엔드 패키지 이름 |
| `auth` | 맵 | `token_field`, `refresh_field`(로그인 응답의 토큰 필드), `refresh_op`(갱신 operationId), `store`(`localStorage`/`memory`, 기본 `localStorage`), `role_field`(메뉴 역할 필터가 읽을 `auth.claims` 필드 이름, 예 `Role`). STML action이 `ctx["session"]`에 쓰는 필드는 `token_field`·`refresh_field`만이다(STMFV-003) |
| `defaultLayout` | 문자열 | 레이아웃을 정하지 않은 STML 페이지에 씌울 기본 레이아웃 이름 |
| `index` | 문자열 | `/` 경로가 이동할 STML 페이지 이름 |
| `packages` | 맵: npm 패키지 이름 → 버전 범위(문자열) | 컴포넌트 `.tsx`(`<app>/frontend/components/`)가 import하는 npm 패키지. 생성 프런트엔드 `package.json`의 `dependencies`에 고정 의존성과 함께 이름순으로 들어간다. 안 쓰면 고정 의존성만 |

- `packages`는 버전을 프로젝트에 한 번만 적는 곳이다: `uqr: ^0.1.3`, `"@scope/name": "~1.0.0"`. `@`로 시작하는 이름과 숫자처럼 보이는 버전(`"1"`)은 따옴표로 감싼다(맵이 아니거나 버전이 문자열이 아니면 MFP-004). 생성 앱이 이미 쓰는 패키지(`react`, `react-dom`, `react-router`, `@tanstack/react-query`, `openapi-fetch`와 `vite`·`typescript` 같은 개발 의존성)는 적지 않는다. 적으면 `yongl gen`이 오류로 멈춘다.
- 시각 결정(색·글꼴·간격·반지름·`@theme` 토큰)은 manifest가 아니라 app마다의 `yongol/<app>/style.css`가 정한다. 경로 키는 없고 공용 시트도 없다. 파일이 있는지는 style 판독기가 읽을 때 본다.
- 프런트엔드를 만들지는 `enabled` 하나로만 정한다. true여도 적는다. 안 쓰면 꺼지지도 켜지지도 않은 채 MFV-058(check)로 생성을 막는다(검사 동안은 켜진 것으로 본다). `lang`·`framework`가 비었다고 꺼진 것으로 보지 않는다.
- `enabled: true`면 `lang`·`framework`가 필수다(MFV-059). 생성기가 만들 대상이고 지원하는 짝은 `typescript`·`react`뿐이다(MFV-052). 켜져 있으면 `frontend/`를 가진 app마다 프런트엔드 앱 하나를 만든다.
- `enabled: false`면 순수 백엔드다: 어느 app의 Style(`style.css`)과 STML(`frontend/`)도 읽지도 검사하지도 않는다. 다른 프런트엔드 키(`lang`, `framework`, `auth`, `index`, `packages` …)는 적어 두어도 **무시한다**: MFV-052 등을 검사하지 않고, `Resolve`는 프런트엔드를 끈다(`Effective.Frontend` 거짓).
- 예전 키 `theme`(shadcn 토큰 맵), `design`(DESIGN.md 경로), `style`(시트 경로)은 없어졌다. 쓰면 MFP-003이고 안내가 붙는다: `theme`의 값은 `yongol/<app>/style.css`의 `@theme`로 옮기고, DESIGN.md와 `style`이 가리키던 시트는 `yongol/<app>/style.css`로 옮긴다.

## app 블록 (`<app>:`)

app 폴더 이름과 같은 루트 키에 그 app만 덮어쓸 값을 적는다. 블록이 없는 app 폴더는 루트 값을 그대로 물려받는다. 폴더 없이 블록만 있으면 MFV-066이다(폴더를 알 때).

| 키 | 값 | 뜻 |
|---|---|---|
| `route_prefix` | `/`로 시작하는 문자열 | 그 app API의 경로 접두사(백엔드 하나의 라우트 그룹). `/`로 시작하지 않으면 MFV-047. app끼리 겹치지 않는다(MFV-045): 블록이 없거나 비운 app은 빈 접두사이고, 빈 접두사도 한 번만 |
| `auth_mode` | `cookie` / `bearer` / `hybrid` | 비우면 `backend.auth.mode`를 물려받는다. 다른 값은 MFV-046 |
| `cors` | CORS 맵 | 비우면 `backend.cors`를 물려받는다 |
| `domains` | 호스트 이름 목록 | 이 app이 응답하는 호스트 이름들(예 `[admin.example.com]`). 안 쓰면 호스트를 가리지 않는다. 적으면 하나 이상(빈 목록 MFV-069), 값마다 소문자 호스트 이름(점으로 나눈 라벨, 라벨은 `a-z`·`0-9`·안쪽 `-`로 1..63자, 전체 253자 이하. 스킴·포트·경로·와일드카드·대문자는 MFV-069). 같은 호스트를 두 번(한 app 안이나 두 app에) 적으면 MFV-070 |
| `roles` | 역할 id 목록 | 이 app에 들어올 수 있는 역할(루트 `roles`의 id나 예약 역할). 안 쓰면 제한 없음. 적으면 하나 이상, 중복 없이, 모두 아는 역할(MFV-074) |
| `mobile` | 맵 | 해당 app의 OpenAPI·AsyncAPI로 생성할 모바일 앱과 접속 주소(MFV-087). 생략하면 모바일 프로젝트를 만들지 않는다 |

- 생성 백엔드는 app마다 라우트 그룹 하나(`route_prefix`)를 만들고, `domains`를 적은 app의 그룹은 요청 Host(포트를 뗀 이름)가 목록에 있을 때만 응답한다(아니면 404). `roles`를 적은 app의 그룹은 인증된 요청의 역할(`Role` 또는 `Roles` 클레임, 여럿이면 하나만 맞아도 된다)이 목록에 없으면 403이다. 인증이 필요 없는 op(guest)는 영향을 받지 않는다. 로그인 때 역할이 맞지 않는 토큰을 거절하지는 않는다.
- 생성기는 아직 app별 `auth_mode`·`cors`로 따로 만들지 않는다. 인증 전송 방식과 CORS 미들웨어는 `backend.auth.mode`·`backend.cors` 하나로 만든다. app 값은 검사(MFV-022 등)에만 쓰인다.
- `domains`로 CORS `allow_origins`를 저절로 만들지 않는다. CORS는 `cors`에 따로 적는다.
- 블록 안에 예전 키 `openapi`, `frontend`, `style`을 쓰면 MFP-003이다(고정 위치 `<app>/api/openapi.yaml`, `<app>/frontend/`, `<app>/style.css`).
- 예전 루트 키 `domains:`(도메인 블록)는 없어졌다. 쓰면 MFP-003이고 app 폴더로 옮기라는 안내가 붙는다.

### 모바일 앱 선택

기존 app 이름이 `phone`이면 manifest의 그 블록 안에 적는다. `frontend.enabled`는 웹 화면 생성 여부만 정한다.

```yaml
phone:
  mobile:
    targets: [android, ios]
    application_id: com.example.phone
    origin: https://gateway.example
```

- `targets`에는 `android`, `ios` 중 하나 이상을 중복 없이 넣는다.
- `application_id`는 Android 패키지와 iOS 번들에 쓸 역도메인 식별자다. 점으로 나눈 부분이 둘 이상이고 각 부분은 영문 소문자로 시작하며 나머지도 영문 소문자와 숫자만 쓴다. Java·Kotlin·Swift 예약어는 쓰지 않는다.
- `origin`은 `https://호스트` 또는 `https://호스트:포트`다. 소문자 도메인이나 IP 주소를 쓴다. IPv6 주소는 대괄호로 감싼다. 사용자 정보·끝 슬래시·경로·쿼리·프래그먼트를 넣지 않는다. HTTP 작업의 경로는 `route_prefix`와 OpenAPI에서, WSS 경로는 AsyncAPI 채널에서 가져온다.
- `yongl gen`은 선택에 따라 `ARTS/android/phone`, `ARTS/ios/phone`에 프로젝트를 만든다. 사용자가 쓴 Kotlin 파일은 `phone/custom/android/`, Swift 파일은 `phone/custom/ios/`에 둔다. 두 원본 디렉터리는 명세 폴더 안에 둔다. 각 플랫폼의 `custom/`으로 복사한 파일은 다시 생성할 때 덮어쓴다.

#### 앱의 시작 화면

모바일 원본에 시작 화면이 없으면 기본 화면을 사용한다. 다음 파일을 정확히 해당 플랫폼 원본 폴더 바로 아래 두면 생성한 앱이 그 화면으로 시작한다. 하위 폴더의 동명 파일은 시작 화면을 바꾸지 않는다.

| 원본 파일 | 선언 |
|---|---|
| `<app>/custom/android/YongolApp.kt` | `package yongol.app`에 Compose의 `@Composable fun YongolApp()` |
| `<app>/custom/ios/YongolApp.swift` | SwiftUI의 `struct YongolApp: View` |

사용자 코드에서는 생성된 HTTPS·WSS 클라이언트를 호출할 수 있다. 기기 인증서 선택, 로그인 인계, 수신자와 회신 식별자 처리, 실패한 전송의 재시도는 앱의 업무에 맞게 구현한다. 웹 화면에 기기 인증 정보를 넘기지 않는다.

#### 지원하는 계약

- HTTPS 작업은 `operationId`로 고른다. 경로·쿼리·헤더의 단일 문자열, 정수, 수, 불 값을 사용한다. 본문은 선언한 형식의 바이트로 전송한다. 형식이 여럿이면 `application/json`을 먼저 선택한다. 응답은 상태별로 본문 형식을 하나만 선언한다. 공개 작업과 Bearer 인증 작업을 지원한다. 위임 인증용 서버 헤더를 사용자의 신원으로 만들지 않는다.
- 필수 쿠키 매개변수, 필수 객체·배열 매개변수, 필수 멀티파트 요청처럼 모바일 클라이언트가 표현할 수 없는 필수 계약은 생성 오류다. 지원하지 않는 선택 매개변수나 선택 본문은 생성에서 빠진다.
- WebSocket 계약은 `wss`만 지원한다. 서버 명세의 수신 작업은 모바일에서 송신이고 송신 작업은 수신이다. 클라이언트 명세의 방향은 유지한다. 메시지와 회신 이름을 사용하되 회신의 업무 식별자와 재전송 기준은 앱이 정한다.
- HTTPS와 WSS는 같은 호스트와 포트를 쓴다. 서버가 다른 포트에서 받는다면 모바일 앱이 접속할 한 주소에서 두 경로를 처리할 수 있어야 한다. `X509` 채널은 기기 인증서가 없으면 연결하지 않는다. 생성물에는 기기 인증서나 토큰을 넣지 않는다.

## 내장 백엔드와 그 밖

| 블록 | 키 |
|---|---|
| `session`, `cache`, `queue` | `backend`: `postgres` / `memory`(소문자 그대로) |
| `file` | `backend`: `s3` / `local`; `s3`: `{bucket, region}`; `local`: `{root}` |
| `authz` | `package`: authz 패키지 import 경로 |
| `deploy` | `image`, `domain`(문자열) |

TANGDOWN 문서가 `tangstd/session`·`tangstd/cache`·`tangstd/file`을 참조하면 그 블록(`session`·`cache`·`file`)이 있어야 한다(TGMFV-004): 생성 백엔드가 그 블록으로 저장소를 고른다.

## 기본값 (Resolve)

| 값 | 기본 |
|---|---|
| `backend.controller` | `openapi` |
| `backend.lang` / `framework` | `go` / OpenAPI는 `gin`, OpenCLI는 `cobra`, 여러 계약이거나 `asyncapi`면 없음 |
| `auth.secret_env` | `JWT_SECRET` |
| `auth.mode` | `bearer` |
| `auth.access_token_ttl` / `refresh_token_ttl` | `15m` / `168h` |
| `mfa.pending_ttl` / `setup_ttl` | `5m` / `10m` |
| `auth.cookie.same_site` | `Lax` |
| `auth.csrf.enabled` | 켜짐 |
| `cors.enabled` | 꺼짐 |
| `frontend.auth.store` | `localStorage` |
| `features` | `features.yaml`(파일 하나) |
| `frontend.packages` | 없음(고정 의존성만) |
| `metrics.enabled` / `path` | 켜짐 / `/metrics` |
| `tracing.enabled` | 꺼짐 |
| `http.port` | 8080 |
| `ws.port` | 없음(적어야 한다) |
| 블록 없는 app | `route_prefix` 빈 값, `auth_mode`·`cors`는 백엔드 값, `domains` 없음(호스트를 가리지 않음) |

## 예

최소(bearer, app 폴더 하나, app 블록 없음):

```yaml ok
apiVersion: yongol/v1
kind: Project
metadata:
  name: shop
  version: "0.1.0"
  logo: brand/logo.png
roles: []
backend:
  module: github.com/acme/shop
  tangdown: ko
  auth:
    type: jwt
    secret_env: JWT_SECRET
    user_table: users
    claims:
      ID: id:int64
      Email: email:string
      Role: role:string
  rate_limit:
    Login:
      rate: 5
      period: 1m
  http:
    trusted_proxies: ["10.0.0.0/8"]
frontend:
  enabled: true
  lang: typescript
  framework: react
  bundler: vite
```

순수 백엔드(프런트엔드 없음, Style·STML 없음):

```yaml ok
apiVersion: yongol/v1
kind: Project
metadata:
  name: ledger
  version: "0.1.0"
roles: []
backend:
  module: github.com/acme/ledger
  tangdown: ko
  auth:
    type: jwt
    user_table: users
    claims:
      ID: id:int64
  rate_limit:
    Login: {rate: 5, period: 1m}
  http:
    trusted_proxies: ["10.0.0.0/8"]
frontend:
  enabled: false
```

쿠키 인증, 2FA, CORS, 보안 헤더, 관측, 내장 백엔드까지 쓴 것:

```yaml ok
apiVersion: yongol/v1
kind: Project
metadata:
  name: shop
  version: "0.1.0"
  description: online shop
  title: Acme Shop
  logo: brand/logo.svg
  images: brand/images
features: features/
roles:
  - id: seller
    desc: 상품을 올려 파는 사용자
backend:
  lang: go
  framework: gin
  module: github.com/acme/shop
  tangdown: ko
  middleware: [bearerAuth]
  auth:
    type: jwt
    secret_env: JWT_SECRET
    user_table: users
    claims:
      ID: id:uuid
      Email: email:string
      Roles: roles:[]string
    access_token_ttl: 15m
    refresh_token_ttl: 720h
    detect_reuse_logout_all: true
    mode: hybrid
    cookie:
      access_name: __Host-access
      refresh_name: __Host-refresh
      same_site: Strict
    csrf:
      header_name: X-CSRF-Token
      exempt_paths: [/webhooks/stripe]
    mfa:
      issuer: Shop
      required_roles: [admin]
      encrypt_key_env: MFA_ENCRYPT_KEY
      encrypt_key_previous_env: MFA_ENCRYPT_KEY_OLD
      pending_ttl: 5m
      setup_ttl: 10m
      max_attempts: 5
      lockout: 15m
      backup_codes: 10
  rate_limit:
    Login: {rate: 5, period: 1m}
    VerifyMFA: {rate: 5, period: 1m, key: ip}
  cors:
    enabled: true
    allow_origins: ["https://shop.example.com"]
    allow_methods: [GET, POST, PUT, DELETE]
    allow_credentials: true
    max_age: 12h
  http:
    port: 8080
    body_limit: 1MiB
    multipart_limit: 32MiB
    header_limit: 16KiB
    trusted_proxies: ["10.0.0.0/8", "127.0.0.1"]
    overrides:
      UploadImage: {multipart_limit: 64MiB}
  observability:
    metrics:
      path: /metrics
      buckets: [0.01, 0.1, 0.5, 1, 5]
    tracing:
      enabled: true
      service_name: shop
      exporter: otlp
      otlp_endpoint: otel-collector:4317
      sample_rate: 0.1
  security_headers:
    profile: production
    hsts: {max_age: 31536000, include_subdomains: true}
    csp:
      directives:
        default-src: ["'self'"]
        img-src: ["'self'", "data:"]
    x_frame_options: DENY
    referrer_policy: strict-origin-when-cross-origin
    permissions_policy:
      camera: []
  error:
    request_id: {trust_upstream: false, header: X-Request-ID}
    default_locale: ko
    expose_internal_error: false
frontend:
  enabled: true
  lang: typescript
  framework: react
  bundler: vite
  name: shop-web
  auth:
    store: memory
    role_field: Roles
  index: home
  packages:
    uqr: ^0.1.3
session:
  backend: postgres
cache:
  backend: memory
queue:
  backend: postgres
file:
  backend: s3
  s3: {bucket: shop-uploads, region: ap-northeast-2}
deploy:
  image: ghcr.io/acme/shop
  domain: shop.example.com
```

app 둘(`yongol/admin/`, `yongol/shop/`):

```yaml ok
apiVersion: yongol/v1
kind: Project
metadata:
  name: market
  version: "0.1.0"
  logo: brand/logo.png
  images: brand/images
roles:
  - id: staff
    desc: 장터를 운영하는 직원
backend:
  module: github.com/acme/market
  tangdown: ko
  auth:
    type: jwt
    user_table: users
    claims:
      ID: id:int64
      Role: role:string
  rate_limit:
    Login: {rate: 5, period: 1m}
  http:
    trusted_proxies: ["10.0.0.0/8"]
frontend:
  enabled: true
  lang: typescript
  framework: react
  bundler: vite
admin:
  route_prefix: /admin
  auth_mode: cookie
  domains: [admin.market.example]
  roles: [staff, admin]
shop:
  route_prefix: /shop
  domains: [market.example, www.market.example]
```

## 자주 틀리는 것

| 틀린 꼴 | 바른 꼴 | 코드 |
|---|---|---|
| `auth.secret: abc123` | `secret_env: JWT_SECRET`(키는 환경 변수에) | MFV-008 |
| `ID: id` (타입 없음) | `ID: id:int64` | MFV-013 |
| `ID: user.id:int64:pk` | `:`는 하나: `ID: id:int64` | MFP-008 |
| `user_id: id:int64` (필드 이름 소문자) | `UserID: id:int64` | MFV-016 |
| `refresh_token_ttl: 7d` | `168h` | MFV-021 |
| `port: "8080"` | `port: 8080` | MFP-004 |
| `period: 60`, `cors.max_age: 3600` (정수) | `period: 1m`, `max_age: 1h` | MFP-004 |
| `same_site: lax` | `same_site: Lax` | MFV-018 |
| `auth.type: none` (인증 없음) | OpenAPI는 `jwt`나 `tongmun`, 인증 블록 필수 | MFV-007, MFV-006 |
| `auth.type: tongmun`에 `secret_env`, `claims` 등 | `type`만 | MFV-007 |
| `rate_limit`을 `auth` 안에 | `backend.rate_limit` | MFP-003 |
| `rate_limit`에 `Login` 없음 | `Login: {rate: 5, period: 1m}` | MFV-024 |
| `cors`에 설정만 쓰고 `enabled` 없음 | `enabled: true` | MFL-011 |
| `allow_origins: ["*"]` + `allow_credentials: true` | 실제 출처를 나열 | MFV-036 |
| `mode: cookie` + `csrf.enabled: false` | CSRF를 끄지 않는다(`exempt_paths`로 경로만 뺀다) | MFV-022 |
| `domains: {admin: {openapi: api/admin.yaml, frontend: frontend/admin}}` | `yongol/admin/api/openapi.yaml`, `yongol/admin/frontend/`로 옮기고 남은 값은 `admin: {route_prefix: …}` | MFP-003 |
| `yongol/api/openapi.yaml`, `yongol/frontend/`(루트에 바로) | `yongol/<app>/api/openapi.yaml`, `yongol/<app>/frontend/` | MFV-068 |
| `shop:` 블록, `yongol/shop/` 폴더 없음 | 폴더 이름과 같은 키 | MFV-066 |
| features 카탈로그에 `roles:` | manifest 루트 `roles:` | MFV-071 |
| `yongol/Admin/`, `yongol/backend/` | `yongol/admin/`, `yongol/back-office/` | MFV-067 |
| `domains: [https://admin.example.com]`, `domains: []` | `domains: [admin.example.com]` 또는 키를 지운다 | MFV-069 |
| 두 app에 같은 `domains` 값 | 호스트 하나는 app 하나에만 | MFV-070 |
| `backend.tangdown` 없음 | `tangdown: ko`(한국어 TANGDOWN) 또는 `tangdown: en` | MFV-060 |
| `frontend` 블록 없음, `frontend: {lang: typescript}`(enabled 없음) | `frontend: {enabled: false}`(순수 백엔드) 또는 `enabled: true` | MFV-058 |
| `frontend: {enabled: true}`(lang·framework 없음) | `enabled: true`, `lang: typescript`, `framework: react` | MFV-059 |
| `route_prefix: admin` | `/admin` | MFV-047 |
| `backend.databases: {main: {dir: db}}` | `dbs/main/` 폴더(manifest에 DB를 적지 않는다) | MFP-003 |
| `default_layout:` | `defaultLayout:` (camelCase 예외) | MFP-003 |
| `frontend.theme: {primary: …}`, `frontend.design: DESIGN.md`, `frontend.style: style.css` | `yongol/<app>/style.css`(`@theme`)에 쓰고 키는 지운다 | MFP-003 |
| `metadata.favicon: favicon.ico`, `metadata.og_image: og.png` | `metadata.images` 폴더에 `favicon.ico`·`og-image.png`(또는 `logo`에서 파생) | MFP-003 |
| 프런트엔드가 켜졌는데 `metadata.logo` 없음 | `logo: brand/logo.png`(긴 변 512px 이상 PNG·WebP) | MFV-061 |
| SVG 로고만 두고 `images` 없음 | PNG·WebP 로고, 또는 `images`에 여섯 파일을 모두 | MFV-065 |
| `images` 폴더에 `favicon-32.png`, `site.webmanifest` | 세트 이름만 둔다(웹 매니페스트는 생성기가 만든다) | MFV-063 |
| `features: features.json` | `features: features/` | MFV-057 |
| `---`로 문서 나누기, `<<: *base` | 한 문서에 키를 펼쳐 쓴다 | MFP-006, MFP-007 |
