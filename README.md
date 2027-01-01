# 용골 (Yongol)

[![version](https://img.shields.io/badge/version-v1.2.3-blue)](https://github.com/park-jun-woo/yongol/releases)
[![License: MITNC-1.1](https://img.shields.io/badge/License-MITNC--1.1-yellow)](LICENSE)

용골은 애플리케이션의 기능, 외부 계약(OpenAPI, OpenCLI, AsyncAPI), 업무 흐름과 데이터 구조를 명세로 관리하고, 서로 맞는지 검사한 뒤 코드를 생성한다. 실행 명령은 `yongl`이다.

이 저장소 자체가 용골로 만든 CLI 프로젝트다. 예를 들어 `check`가 받는 인자는 [OpenCLI 계약](yongol/cli/api/opencli.yaml)에, 수행할 작업은 [기능 목록](yongol/cli/features.yaml)에, 실행 순서와 실패 조건은 [Check.md](yongol/cli/services/project/Check.md)와 [Diagnostics.md](yongol/cli/services/project/Diagnostics.md)에 있다. 용골은 이 명세들로 자신의 Go 소스를 다시 생성한다.

v1.0.2부터 모든 프로젝트에서 `metadata.version`이 필수다. 기존 명세의 `metadata`에 프로젝트의 실제 버전을 문자열로 추가한다. v1.0.1은 이 필드를 인식하지 못하므로 v1.2.3으로 업데이트한다. v1.1.0부터 Go 엔진이 이 저장소에 들어 있다. 별도 저장소인 yongolcore는 v1.0.x에만 쓴다.

## Windows에서 설치하기

v1.2.3부터 Windows x64에서 PowerShell로 용골을 실행할 수 있다. 실행 파일 이름은 `yongl.exe`다. WSL, Docker, 별도 Tangdown 실행 파일, C 컴파일러 없이 배포본을 사용할 수 있다.

WinGet에 패키지가 등록되면 아래 명령으로 설치한다. 검색 결과에 아직 없다면 [v1.2.3 Windows 배포본](https://github.com/park-jun-woo/yongol/releases/download/v1.2.3/yongl-windows-amd64.zip)을 내려받아 압축을 풀고 `yongl.exe`가 든 폴더를 사용자 PATH에 추가한다.

```powershell
winget install --id ParkJunWoo.Yongol --exact --source winget
```

`yongl gen`은 Go를 호출한다. `go version` 명령을 찾지 못하면 `winget install --id GoLang.Go --exact`로 Go를 설치한다. 새 PowerShell을 열고 비어 있는 작업 폴더에서 다음 순서로 시험한다. 처음 생성할 때 Go가 필요한 도구와 모듈을 내려받는다.

```powershell
yongl --version
yongl init demo
Set-Location demo
yongl check yongol
yongl gen yongol artifacts
Set-Location artifacts/backend
go run ./cmd/demo
```

기본 CLI 프로젝트는 이대로 실행된다. OpenAPI에는 `oapi-codegen`, SQL 생성에는 `sqlc`, 스타일 검사에는 Tailwind CSS v4가 추가로 필요하다. 생성된 웹 앱의 Node.js와 데이터베이스는 해당 앱의 실행 환경에서 준비한다.

Windows에서 용골 자체를 소스로 빌드하려면 Go 1.27.5 이상과 x64 MinGW-w64 GCC를 준비하고 저장소 루트에서 `.\scripts\windows.ps1`을 실행한다. 이 스크립트는 임시 폴더 안에서 용골을 두 번 생성하고 새 프로젝트의 생성·빌드·실행을 검증한 뒤 실행 파일 경로와 SHA-256을 출력한다.

## v1.2.2에서 달라진 점

- OpenAPI와 OpenCLI를 함께 사용하는 프로젝트에서 HTTP 앱에 STML 화면을 생성할 수 있다. CLI 전용 앱에는 화면과 스타일시트를 요구하지 않는다.
- [통문 인가 대상 목록](yongol/cli/custom/pkg/openapi/GRAMMAR.md#통문-인가-대상-목록)을 생성하고, [구독 사안 원문](yongol/cli/custom/pkg/tangdown/GRAMMAR.md#구독-사안-원문)을 검증해 복사한다.
- 새로 생성한 Go 서비스에 공통 운영 로그와 선택적인 OTLP 전송이 들어간다. 기존 앱은 원본 명세에서 다시 생성하고 빌드해야 적용된다.

### 공통 운영 로그

생성된 서버는 HTTP 요청과 WebSocket 연결·메시지 처리 결과를 표준 출력에 한 줄짜리 JSON으로 쓴다. 필드는 `timestamp`(UTC), `service`, `version`, `level`, `event`, `trace_id`, `operation`, `result`, `reason`, `duration_ms`다. 서비스 이름과 버전은 프로젝트의 metadata에서 가져온다. 요청 경로, 주소, 쿼리, 헤더 원문, 본문, 오류 문자열과 스택을 운영 로그에 담지 않는다. 명세에서 작업 이름을 찾지 못하면 `unknown`을 쓴다.

통문 등 최초 진입점은 요청마다 추적 ID를 만든다. 서버 훅에서는 `internal/oplog.TraceID(r.Context())`로 읽는다. `backend.auth.type: tongmun`인 HTTP 서비스만 `X-Tongmun-Trace-Id` 헤더 하나를 받아들인다. 값은 소문자 16진수 32자리이며 0으로만 이뤄질 수 없다. 이 값은 인증 수단이 아니다. 서비스에 통문만 접근하도록 네트워크를 격리한다. 사용자 정의 OnHTTP가 라우터에 전달하지 않고 직접 끝낸 요청과 사용자 로그는 자동 수집 대상에서 빠진다.

기본값은 외부 전송 끔이다. 수집하려면 프로세스를 실행하기 전에 `OTEL_EXPORTER_OTLP_LOGS_ENDPOINT`에 전체 URL을 지정한다. 예를 들어 같은 파드의 수집기는 `http://127.0.0.1:4318/v1/logs`로 연결한다. 경로는 정확히 `/v1/logs`다. HTTPS를 사용하고, HTTP는 루프백 주소와 localhost, Kubernetes의 `.svc`와 `.svc.cluster.local`로 끝나는 호스트에만 허용한다. URL 사용자 정보와 쿼리는 허용하지 않는다.

- 일반 CLI는 표준 출력에 업무 결과만 남긴다. 전송을 켜면 선언한 명령 이름과 종료 상태를 포함한 처리 기록만 수집기로 보낸다. 인자와 옵션 값은 보내지 않는다.
- OTLP/HTTP JSON 전송은 최대 1,024건을 대기시키고 128건 또는 1초마다 묶어 처리한다. 요청 제한은 5초다. 종료 시 1초간 전송을 기다리고 취소 후 최대 0.5초 더 기다린다.
- 큐가 차거나 전송에 실패하면 재시도하지 않는다. 표준 오류에 30초마다, 그리고 정상 종료 시 사유별 유실 건수(`log_loss`의 `lost`)를 기록한다. 이 경고는 수집기로 보내지 않는다. 강제 종료나 네트워크 장애가 있어도 보존해야 하는 감사 기록은 별도로 관리한다.

## v1.2.1에서 달라진 점

| 작업 | 적용 방법 |
|---|---|
| 사용자 코드가 처리하는 HTTP·WSS 경로 관측 | [OpenAPI](yongol/cli/custom/pkg/openapi/GRAMMAR.md) 루트의 `x-yongol-observe`에 메서드·정확한 경로·종류·인증 방식을 적는다. 이 목록으로 핸들러를 만들거나 접근을 허가하지 않는다. |
| 중첩 JSON 원문 전달 | [AsyncAPI](yongol/cli/custom/pkg/asyncapi/GRAMMAR.md) 응답의 문자열 키 맵·배열 안에 `json.RawMessage`를 넣는다. 토큰 사이 공백은 줄어들 수 있다. |
| 민감한 JSON 입력 | [OpenCLI](yongol/cli/custom/pkg/opencli/GRAMMAR.md) action에 `x-yongol-stdin: input`을 적고 필수 문자열 인자 `input` 하나를 선언한다. UTF-8 JSON 한 건을 최대 1 MiB까지 표준입력으로 받는다. |
| WSS 중계 | 별도 허브에서 Bearer 검증 함수와 함께 `Hub.ServeBearerRelay`를 사용한다. mTLS 중계는 `Hub.OnRelay`를 유지한다. 서버가 끝날 때 각 허브의 `Shutdown`을 호출한다. |
| 동일 출처 로그아웃 | [manifest](yongol/cli/custom/pkg/manifest/GRAMMAR.md)의 `backend.auth.type: tongmun`에서만 `referrer_policy`의 기본값이 `same-origin`이다. 명시한 값은 우선한다. 요청을 받는 서비스에서 계속 출처를 검증한다. |
| 사안의 일반 규칙 | [TANGDOWN](yongol/cli/custom/pkg/tangdown/GRAMMAR.md)에서 사안마다 최종 주장은 하나다. 여러 조건 중 하나로 성립하는 경우는 문법서의 예외 규칙 예시를 따른다. |
| 진단 확인 | `yongl explain TGV-027`로 최종 주장 개수와 순환 관계의 오류 원인, 수정 전후 예시를 확인한다. |
| 옵션 생략과 빈 값 구분 | OpenCLI 문자열 옵션에 `default`를 적지 않으면 생략과 `--recipient ""`를 구분한다. `default: ""`를 적으면 두 경우 모두 빈 문자열이다. |

### 화면에서만 쓰는 URL 쿼리

예를 들어 확인 화면이 `GET /confirm?user_code=ABC`에서 기기 코드를 읽는다면 이름과 자료형, 길이, 필수 여부는 OpenAPI에 한 번 선언한다. 같은 앱의 STML 화면은 그 값을 읽어 컴포넌트에 전달한다.

```html
<main data-route="/confirm">
  <section data-component="confirmation" data-in='{code: ctx["query"]["user_code"]}'></section>
</main>
```

생성된 React 컴포넌트는 `code`로 값을 받는다. 쿼리를 생략하면 `undefined`, `?user_code=`로 보내면 빈 문자열이다. `features.yaml`에 쿼리 목록을 중복해서 적을 필요가 없다.

`OATGL-001`이 나오면 업무의 TANGDOWN 입력과 [같은 GET 경로의 STML 참조](yongol/cli/custom/pkg/openapi/GRAMMAR.md#화면이-읽는-url-쿼리)를 확인한다. 다른 화면에서 읽은 값이나 고정 HTML에 직접 쓴 JavaScript는 이 검사에서 집계하지 않는다. 참조 여부 검사는 요청자의 권한과 값의 유효성을 보장하지 않는다.

## 첫 프로젝트

`yongl --version`이 `yongl version 1.2.3`을 출력하는지 확인한다. 처음 설치한다면 [Windows에서 설치하기](#windows에서-설치하기) 또는 [소스에서 설치](#소스에서-설치)를 먼저 따른다.

```sh
yongl init demo
cd demo
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/backend && go run ./cmd/demo)
```

`check 0, lint 0`이면 검사와 경고가 모두 깨끗하다. 생성한 `demo`는 기본 업무가 비어 있어 아무것도 출력하지 않고 종료한다. `yongol/cli/services/app/Run.md`에 한국어 TANGDOWN으로 동작을 작성하고 다시 검사·생성한다.

`init`은 폴더 이름을 실행 파일과 Go 모듈 이름으로 쓴다. 영문 소문자로 시작하고 소문자·숫자·하이픈·밑줄만 사용한다. 인자가 없으면 현재 폴더에서 시작하며 기존 `yongol/`은 덮어쓰지 않는다.

**생성에 성공할 조건을 충족하면 기존 출력 폴더를 지우고 새로 쓴다.** 직접 작성한 파일은 출력 폴더 밖에 둔다. 입력 폴더와 출력 폴더 이름은 명령 인자로 정한다.

HTTP 백엔드를 생성하면 통문이 RoleMan에 인가를 요청할 때 쓰는 [OpenAPI 작업 목록](yongol/cli/custom/pkg/openapi/GRAMMAR.md#통문-인가-대상-목록)도 `artifacts/authz.json`에 쓴다. 이 파일은 접근 권한을 부여하지 않는다.

## Android와 iPhone 앱 생성

v1.2.0부터 기존 app의 OpenAPI와 AsyncAPI로 모바일 프로젝트도 만든다. 가령 명세 폴더 안에 `phone/api/`가 있다면 `manifest.yaml`의 `phone` 블록에 다음 설정을 추가한다.

```yaml
phone:
  mobile:
    targets: [android, ios]
    application_id: com.example.phone
    origin: https://gateway.example
```

`targets`에 필요한 플랫폼만 적는다. 모바일 앱이 필요 없으면 `mobile`을 생략한다. 웹 화면을 만드는 `frontend.enabled`와는 별개다. 기준 주소에는 경로와 인증 정보를 넣지 않는다. 전체 규칙은 [manifest 문법서](yongol/cli/custom/pkg/manifest/GRAMMAR.md#모바일-앱-선택)에 있다.

```sh
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/android/phone && gradle assembleDebug)
```

| 대상 | 원본 | 생성 프로젝트 | 확인할 것 |
|---|---|---|---|
| Android | `yongol/phone/custom/android/**/*.kt` | `artifacts/android/phone/` | JDK 17, Android SDK 36, Gradle 8.13으로 debug APK 빌드 |
| iPhone | `yongol/phone/custom/ios/**/*.swift` | `artifacts/ios/phone/` | macOS에서 생성한 `.xcodeproj`를 Xcode로 열고 iPhone 시뮬레이터로 빌드 |

사용자 코드는 원본에서 변경한다. 다시 생성하면 선택한 플랫폼의 `custom/`에 원본 파일을 복사한다. 직접 만든 화면으로 시작하려면 플랫폼 원본 폴더에 [YongolApp.kt 또는 YongolApp.swift](yongol/cli/custom/pkg/manifest/GRAMMAR.md#앱의-시작-화면)를 둔다. 생성만으로 기기 실행이나 배포 서명이 검증되지는 않는다. 앱별 로그인 연동, 기기별 권한과 백그라운드 작업은 별도로 설계하고 시험한다.

Android에서 추가 권한, 수신기 또는 백그라운드 서비스를 선언해야 한다면 생성 후 빌드 과정에서 Gradle 매니페스트 병합을 별도로 구성한다. 현재 `custom/android/`의 Kotlin 파일 복사만으로는 이 선언을 추가할 수 없다. 재생성 때 보존할 원본은 출력 폴더 밖에 둔다.

## 빌드 직후 AuditMan 기준 자료 만들기

`yongl gen`은 소스와 의존성을 준비한다. 배포 파일의 바이트가 확정되는 시점은 컴파일과 자산 복사까지 끝난 뒤다. 빌드 단계의 마지막에 `&& yongl audit SPECS ROOT --out FILE`을 연결한다. 다음은 위의 demo를 생성한 뒤 매번 새 배포 폴더와 신뢰본 폴더를 준비하는 예다.

```sh
stage=$(mktemp -d) &&
trusted=$(mktemp -d) &&
(cd artifacts/backend && GOWORK=off go build -trimpath -buildvcs=false -o "$stage/demo" ./cmd/demo) &&
yongl audit yongol "$stage" --out "$trusted/demo.json" &&
sha256sum "$trusted/demo.json"
```

- `SPECS`에는 빌드에 쓴 명세를 지정한다. 검사 오류나 lint가 있으면 기준 자료를 만들지 않는다. 빌드부터 감사까지 동일한 소스와 고정된 도구 버전을 사용한다. 용골은 임의의 실행 파일이 해당 명세로 만들어졌는지 증명하지 않는다.
- `ROOT`는 배포할 불변 파일만 담은 전용 폴더다. 소스, 로그, 쓰기 가능한 데이터, 비밀 파일, 사용자 이름이 포함된 개인 경로는 넣지 않는다. 링크나 특수 파일이 있으면 실패한다. 검사 중에는 파일을 바꾸지 않는다. 파일 이름 자체도 기준 자료의 일부다.
- `FILE`은 두 입력 폴더 밖의 새 파일이다. 감시 대상이 쓸 수 없는 저장소에 보관하고, 위의 마지막 명령으로 얻은 SHA-256은 신뢰할 수 있는 별도 경로로 AuditMan에 전달한다. 파일과 해시를 함께 바꿀 수 있는 주체에게는 변조를 막을 수 없다.

`yongol-audit/v1` JSON의 `service`와 `version`은 manifest의 이름과 버전이다. 동일한 명세와 동일한 배포 파일 집합을 읽으면 경로와 실행 시각에 관계없이 같은 결과가 나온다.

| 항목 | 의미 |
|---|---|
| `files` | 배포 폴더에 있는 일반 파일 전체. `path`는 슬래시로 구분한 상대 경로이고 `sha256`은 파일 바이트의 소문자 16진수 해시다. |
| `database` | 명세에 있는 DB와 스키마, 테이블, 열 이름, 자료형, NULL 허용 여부다. SQL 본문, 기본값, 행 데이터는 포함하지 않는다. |
| `user_input` | 업무의 요청 인자와 SQL 쓰기 대상을 직접 연결할 수 있는 열의 부분 목록이다. 목록에 없는 열의 출처는 미상이다. 이 명령은 DB에 접속하거나 저장된 값을 읽지 않으며 XSS 감사를 켜지 않는다. |
| `egress`, `writable`, `processes`, `security`, `admin_roles` | 현재 용골 명세만으로 확정할 수 없는 배포 정책은 `null`이다. 파일이 존재해도 해당 파일의 실행 권한을 추론하지 않는다. |
| `image_digest` | 최종 이미지가 아직 확정되지 않아 `null`이다. 실행 파일 해시로 이미지 다이제스트를 대신할 수 없다. |

정책이 `null`이면 미확정이다. 명시적으로 허용 대상이 없는 빈 목록과 구분한다. AuditMan도 미확정 항목을 허용 또는 위반 판정의 근거로 쓸 수 없다.

## 명세 구성

`manifest.yaml`이 있는 폴더가 전체 검사의 기준이다. 아래 경로에서 `<app>`은 앱 이름이며 이 저장소에서는 `cli`다.

| 명세 | 경로 | 역할 |
|---|---|---|
| manifest | [manifest.yaml](yongol/manifest.yaml) | 모듈, 컨트롤러, 인증, 역할과 인프라 |
| features | `<app>/features.yaml` | 기능과 작업, 데이터와 상태 전이 |
| opencli | `<app>/api/opencli.yaml` | 명령, 인자, 옵션 |
| asyncapi | `<app>/api/asyncapi.yaml` | WebSocket으로 받고 답하고 보내는 메시지. `controller`에 `asyncapi`가 있으면 서버, 없고 업무가 `yongol/async`의 `Frames`를 부르면 클라이언트의 계약이다. 둘 다 아니면 읽지 않는다. `ws`·`wss`가 아닌 protocol은 코드를 만들지 않는다 |
| openapi | `<app>/api/openapi.yaml` | HTTP API 계약 |
| tangdown | `<app>/services/**/*.md` | 업무 순서와 판단 규칙 |
| custom | `<app>/custom/pkg/` | TANGDOWN에서 호출하는 사용자 Go 패키지와 테스트 |
| ddl | `dbs/<DB>/*.sql` | PostgreSQL 테이블과 제약 |
| models | `dbs/<DB>/models/<featureId>/*.sql` | sqlc 쿼리 |
| stml | `<app>/frontend/` | 화면, 레이아웃, 컴포넌트 계약 |
| style | `<app>/style.css` | Tailwind CSS v4 토큰과 클래스 |
| hurl | `<app>/tests/*.hurl` | HTTP 시험 |

`backend.module`을 선언하면 Go 백엔드를 생성한다. 무엇을 만들지는 `backend.controller`가 정한다.

| `backend.controller` | 생성물 |
|---|---|
| `openapi`(기본) | Gin HTTP 서버 |
| `opencli`(이 저장소) | Cobra CLI |
| `asyncapi` | WebSocket 서버 |
| `[openapi, asyncapi]` | 한 프로세스에서 도는 HTTP 서버와 WebSocket 서버 |
| `opencli`를 넣은 목록(예: `[openapi, opencli, asyncapi]`) | CLI. 명령 하나의 업무가 `yongol/serve`의 `Run`을 불러 나머지 계약의 서버를 띄운다 |

`backend.controller: [opencli, openapi]`와 `frontend: {enabled: true, lang: typescript, framework: react}`를 함께 쓰면 `yongl gen` 한 번으로 Go CLI·HTTP 서버와 React 화면을 생성한다. `metadata.logo`를 지정하고 OpenAPI 앱마다 `frontend/*.html`과 `style.css`를 둔다. 명령 전용 앱에는 화면 파일이 필요 없다. `YONGOL_TAILWIND_CLI`에 Tailwind v4 실행 파일을 지정해 검사한다. 화면은 `artifacts/frontend/<app>/`에 생성되며 별도로 빌드한다.

`asyncapi`를 선언하지 않은 앱이 `ws`·`wss` 문서를 클라이언트로 쓰면 위 생성물에 메시지를 검증하고 부호화하는 클라이언트 코드(`internal/async`)를 더한다. 접속은 `custom/pkg`가 한다.

WebSocket 서버는 `backend.ws.port`에 HTTP 서버와 따로 연다. `backend.http.tls`와 `backend.ws.tls`에는 인증서 파일의 경로를 담은 환경 변수의 이름을 적는다. TLS는 1.3 이상만 받는다. AsyncAPI의 메시지는 바깥과 주고받는 WebSocket 프레임이고, features의 `publish`·`topics`는 프로세스 안 메모리 큐다. 둘은 이어지지 않는다. 자세한 문법은 `yongl manifest grammar`와 `yongl asyncapi grammar`로 본다.

인증은 manifest의 `backend.auth`에 적는다. 기본은 JWT이고 다음을 더 켤 수 있다. 화면과 업무 흐름은 프로젝트가 적고, 생성 코드는 확인과 거절을 맡는다.

| 블록 | 하는 일 | TANGDOWN 내장 참조 |
|---|---|---|
| `api_key` | 계약에 API 키 스킴을 선언한 곳에서 키를 받는다(키 헤더, 또는 접두어로 가르는 `Authorization: Bearer`). DB에는 해시만 둔다 | `yongol/apikey` |
| `oidc` | OpenID Connect 제공자 하나로 로그인한다. 허용 이메일 목록이 비면 모두 거절한다 | `yongol/oidc` |
| `mfa` | 인증 앱(TOTP)으로 2단계 로그인을 한다. 필요한 표와 쿼리는 문법서에 있다 | `yongol/mfa` |

생성한 HTTP 서버는 횟수 제한과 인증을 마친 뒤에 본문을 읽고 검증한다. 인증이 없는 요청은 형식이 틀려도 401이다. 본문을 읽고 푸는 데 쓰는 메모리는 `backend.http.body_limit`에서 정한 자리를 나눠 쓰고, 자리가 없으면 503으로 답한다. 순서는 `yongl openapi grammar`의 "요청을 처리하는 순서"에 있다. 키를 담는 표를 프로젝트가 따로 갖고 있으면 `api_key` 블록 없이 조회 함수만 넣을 수 있다(`yongl manifest grammar`의 "프로젝트가 찾는 키").

생성 과정에서 사용자 Go 코드와 Hurl 시험을 복사하고 생성한 백엔드에서 `go mod tidy`를 실행한다.

OpenCLI 템플릿을 `extends`로 상속할 때 `manifest.yaml`에 `metadata: {name: tsma, version: "0.8.0"}`을 지정하면 생성한 CLI의 `tsma --version`이 `0.8.0`을 표시한다. 모든 프로젝트가 `metadata.version`을 명시해야 한다. 생략하거나 공백만 쓰면 MFV-003으로 거부한다. 독립 OpenCLI, OpenAPI, AsyncAPI의 계약 버전은 각각 `info.version`에 둔다.

어느 계약을 쓰든 사용자 Go 패키지를 `<app>/custom/pkg/`에 둔다. 가령 `cli/custom/pkg/dataset/`은 TANGDOWN에서 `consumer/pkg/dataset`으로 참조한다. `yongl gen yongol artifacts`를 실행하면 `artifacts/backend/pkg/dataset/`에 복사된다. Go 코드에서 다른 사용자 패키지를 가져올 때는 `<backend.module>/pkg/<패키지>`를 쓴다. 생성된 백엔드에서 `go test ./...`로 검증한다.

다른 서비스에 전송할 [구독 사안 원문](yongol/cli/custom/pkg/tangdown/GRAMMAR.md#구독-사안-원문)은 `<app>/custom/pkg/<패키지>/subscriptions/*.md`에 두고 바로 위 Go 패키지에서 `//go:embed`로 지정한다. 전체 검사에서 원문을 검증하고 생성 시 바이트 그대로 복사한다. 앱의 업무·사안·시스템은 기존대로 `<app>/services/` 아래에 둔다.

## 검사와 진단

```sh
yongl opencli check yongol/cli/api/opencli.yaml
yongl check --json yongol
yongl features codes
yongl explain FTP-002
```

단독 검사는 한 종류의 명세만 읽는다. 전체 검사는 각 명세와 사용자 코드를 읽고 단독 검사에서 오류가 없는 명세 쌍의 참조를 대조한다. 먼저 단독 오류를 고친 뒤 전체 검사를 다시 실행하면 교차 검사 결과를 볼 수 있다.

| 결과 | `check` 종료 코드 | `gen` 동작 |
|---|---|---|
| 진단 없음 | 0 | 생성 진행 |
| lint만 있음 | 0 | 생성 거부, 종료 코드 1 |
| check 오류 있음 | 1 | 생성 거부, 종료 코드 1 |
| 명령 사용법 오류 | 2 | 종료 코드 2 |

- `yongl help`로 전체 명령을 본다. 명세 이름 뒤에 `help`, `grammar`, `codes`를 붙이면 각각 검사 경로와 옵션, 문법, 진단 목록을 볼 수 있다.
- 스타일 검사에는 Tailwind CSS v4 실행 파일이 필요하다. `check`와 `style check`는 `--tailwind CLI`를 받는다. 생성까지 같은 파일을 쓰려면 `YONGOL_TAILWIND_CLI`를 설정한다.
- `yongl gen INPUT ARTIFACTS --out FILE`은 진단 매뉴얼이 하나일 때 지정한 파일에도 복사한다.
- `yongl import OPENAPI OUT`은 OpenAPI 3 파일 또는 URL의 작업을 TANGDOWN에서 호출할 Go 패키지로 만든다. 출력 위치는 보통 `yongol/internal/<이름>`이다.

## 소스에서 설치

이 저장소 하나만 있으면 된다. Go 1.27.5 이상과 cgo용 C 컴파일러를 준비한다. 의존 모듈은 [go.mod](yongol/cli/custom/go.mod)에 적힌 릴리즈 버전을 내려받으므로 첫 빌드에는 네트워크가 필요하다.

설치된 `yongl` 없이 시작한다. 아래 명령은 Bash에서 저장소 루트를 기준으로 실행한다. 엔진 소스로 첫 CLI를 만들고, 그 CLI로 같은 명세를 검사하고 다시 생성한 뒤 두 백엔드가 같은지 확인한다.

```sh
set -eu
export GOWORK=off
repo=$PWD
seed=$(mktemp -d)
(cd yongol/cli/custom && go run "$repo/scripts/bootstrap.go" "$repo/yongol" "$seed/first")
(cd "$seed/first/backend" && go mod tidy && go build -o ../yongl ./cmd/yongl)
"$seed/first/yongl" check "$repo/yongol"
"$seed/first/yongl" gen "$repo/yongol" "$seed/next"
diff -r "$seed/first/backend" "$seed/next/backend"
(cd "$seed/next/backend" && go build -o ../yongl ./cmd/yongl)
"$seed/next/yongl" --version
```

임시 폴더 경로는 `$seed`에 남는다. 설치하려면 같은 셸에서 `(cd "$seed/next/backend" && go install ./cmd/yongl)`을 실행하고 Go 설치 경로를 `PATH`에 추가한다.

## 용골 자체를 변경할 때

이 저장소는 다른 용골 프로젝트와 같은 구조를 쓴다. Go 엔진은 [custom/pkg](yongol/cli/custom/pkg/)에 있고, 명령별 TANGDOWN이 `consumer/pkg/cli`로 참조한다. `gen`은 엔진 소스를 생성한 백엔드의 `pkg/`로 복사하므로 별도 엔진 저장소가 필요 없다.

| 경로 | 내용 |
|---|---|
| [services/project](yongol/cli/services/project/) | 명령별 업무 |
| [services/reference](yongol/cli/services/reference/) | 도움말과 진단 안내 |
| [services/check](yongol/cli/services/check/) | 엔진의 검사 순서와 생성 허용 조건 |
| `services/<명세>` | 진단 코드별 사안 |
| [custom/pkg/cli](yongol/cli/custom/pkg/cli/) | 명령이 부르는 호스트 함수 |
| [custom/pkg/yongol](yongol/cli/custom/pkg/yongol/) | 명세 읽기와 Go 패키지 연결 |
| [custom/pkg/generate](yongol/cli/custom/pkg/generate/) | 코드 생성기와 템플릿 |
| [custom/pkg/ground](yongol/cli/custom/pkg/ground/) | `services/check`가 부르는 호스트 함수 |
| [custom/pkg/internal/cli_test](yongol/cli/custom/pkg/internal/cli_test/) | 자가생성과 명령별 시험 |

각 패키지의 설계 기준은 [pkg/README.md](yongol/cli/custom/pkg/README.md)에 있다. `custom/go.mod`의 모듈 이름은 [manifest](yongol/manifest.yaml)의 `backend.module`과 같아야 한다. 그래야 같은 import 경로가 `custom/`과 생성한 백엔드에서 모두 맞는다. 이 저장소의 TANGDOWN은 manifest의 `tangdown: ko`를 따른다.

```sh
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/backend && GOWORK=off go build -o ../yongl ./cmd/yongl)
./artifacts/yongl --version
./artifacts/yongl check yongol
```

엔진 시험은 `yongol/cli/custom/`에서 돌린다. 생성한 백엔드에는 `testdata`를 복사하지 않으므로 그곳에서는 자료를 읽는 시험이 실패한다. `TestSelfHost`는 세 세대를 연속으로 생성해 파일을 비교한다. 명령별 시험은 `artifacts/yongl`을 쓰고, 이 파일이 없으면 건너뛴다. 다른 실행 파일은 절대 경로로 지정한다.

```sh
cd yongol/cli/custom
GOWORK=off go test -p 4 -count=1 ./...
GOWORK=off go vet -p 4 ./...
GOWORK=off go test -count=1 ./pkg/internal/cli_test -args /absolute/path/to/yongl
```

`services/check`를 바꾸면 엔진이 쓰는 생성 코드도 갱신한다. `yongl gen` 뒤에 `artifacts/backend/internal/tangdown/cli/services/check/`의 Go 파일을 `yongol/cli/custom/pkg/internal/check/`에 같은 배치로 복사한다.

용골은 공개된 `tangine`, `tang*`, `stml` 모듈로 빌드한다. 사용자 프로젝트가 로컬 소스를 써야 하면 `<app>/custom/go.mod`에 버전 없는 `replace`로 경로를 적는다. 생성한 `go.mod`가 이 경로를 이어받는다.

## 에이전트 스킬

저장소 루트에서 다음 명령으로 [용골 스킬](SKILL.md)을 설치한다.

```sh
npx skills add . --skill yongol
```

스킬은 명세 편집, 검사, 진단 해석과 재생성 절차를 안내한다. 실행 파일은 위 설치 절차로 준비한다.

[기여자](CONTRIBUTORS.md) · [MITNC-1.1 라이선스](LICENSE) · [고지](NOTICE)
