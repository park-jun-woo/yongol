# 용골 (Yongol)

[![version](https://img.shields.io/badge/version-v1.1.0-blue)](https://github.com/park-jun-woo/yongol/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow)](LICENSE)

용골은 애플리케이션의 기능, 외부 계약, 업무 흐름과 데이터 구조를 명세로 관리하고, 서로 맞는지 검사한 뒤 코드를 생성한다. 실행 명령은 `yongl`이다.

이 저장소 자체가 용골로 만든 CLI 프로젝트다. 예를 들어 `check`가 받는 인자는 [OpenCLI 계약](yongol/cli/api/opencli.yaml)에, 수행할 작업은 [기능 목록](yongol/cli/features.yaml)에, 실행 순서와 실패 조건은 [Check.md](yongol/cli/services/project/Check.md)와 [Diagnostics.md](yongol/cli/services/project/Diagnostics.md)에 있다. 용골은 이 명세들로 자신의 Go 소스를 다시 생성한다.

v1.0.2부터 모든 프로젝트에서 `metadata.version`이 필수다. 기존 명세의 `metadata`에 프로젝트의 실제 버전을 문자열로 추가한다. v1.0.1은 이 필드를 인식하지 못하므로 용골과 용골코어를 함께 v1.1.0으로 업데이트한다.

## 첫 프로젝트

`yongl --version`이 `yongl version 1.1.0`을 출력하는지 확인한다. 처음 설치한다면 [소스에서 설치](#소스에서-설치)를 먼저 따른다.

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

## 명세 구성

`manifest.yaml`이 있는 폴더가 전체 검사의 기준이다. 아래 경로에서 `<app>`은 앱 이름이며 이 저장소에서는 `cli`다.

| 명세 | 경로 | 역할 |
|---|---|---|
| manifest | [manifest.yaml](yongol/manifest.yaml) | 모듈, 컨트롤러, 인증, 역할과 인프라 |
| features | `<app>/features.yaml` | 기능과 작업, 데이터와 상태 전이 |
| opencli | `<app>/api/opencli.yaml` | 명령, 인자, 옵션 |
| openapi | `<app>/api/openapi.yaml` | HTTP API 계약 |
| tangdown | `<app>/services/**/*.md` | 업무 순서와 판단 규칙 |
| custom | `<app>/custom/pkg/` | TANGDOWN에서 호출하는 사용자 Go 패키지와 테스트 |
| ddl | `dbs/<DB>/*.sql` | PostgreSQL 테이블과 제약 |
| models | `dbs/<DB>/models/<featureId>/*.sql` | sqlc 쿼리 |
| stml | `<app>/frontend/` | 화면, 레이아웃, 컴포넌트 계약 |
| style | `<app>/style.css` | Tailwind CSS v4 토큰과 클래스 |
| hurl | `<app>/tests/*.hurl` | HTTP 시험 |

`backend.module`을 선언하면 Go 백엔드를 생성한다. 기본 컨트롤러는 Gin이고, 이 저장소처럼 `backend.controller: opencli`를 지정하면 Cobra CLI를 만든다. 생성 과정에서 사용자 Go 코드와 Hurl 시험을 복사하고 생성한 백엔드에서 `go mod tidy`를 실행한다.

OpenCLI 템플릿을 `extends`로 상속할 때 `manifest.yaml`에 `metadata: {name: tsma, version: "0.8.0"}`을 지정하면 생성한 CLI의 `tsma --version`이 `0.8.0`을 표시한다. 모든 프로젝트가 `metadata.version`을 명시해야 한다. 생략하거나 공백만 쓰면 MFV-003으로 거부한다. 독립 OpenCLI와 OpenAPI의 계약 버전은 각각 `info.version`에 둔다.

OpenCLI와 OpenAPI 모두 사용자 Go 패키지를 `<app>/custom/pkg/`에 둔다. 가령 `cli/custom/pkg/dataset/`은 TANGDOWN에서 `consumer/pkg/dataset`으로 참조한다. `yongl gen yongol artifacts`를 실행하면 `artifacts/backend/pkg/dataset/`에 복사된다. Go 코드에서 다른 사용자 패키지를 가져올 때는 `<backend.module>/pkg/<패키지>`를 쓴다. 생성된 백엔드에서 `go test ./...`로 검증한다.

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

첫 빌드에는 [yongolcore](https://github.com/park-jun-woo/yongolcore)의 생성기가 필요하다. Go 1.27.4 이상과 cgo용 C 컴파일러를 준비한다. 로컬 의존성의 Go 요구 버전도 확인한다. 예를 들어 현재 `tangast/go`에는 Go 1.27.5가 필요하다.

1. 같은 상위 폴더에 `park-jun-woo/`와 `tangine/`를 둔다. 전자에 이 저장소와 `yongolcore`, [stml](https://github.com/park-jun-woo/stml)을, 후자에 [go.mod](https://github.com/park-jun-woo/yongolcore/blob/HEAD/go.mod)의 로컬 `replace`가 가리키는 저장소들을 받는다.
2. `yongolcore/`에서 [최초 부트스트랩](https://github.com/park-jun-woo/yongolcore#최초-부트스트랩)을 따른다. 의존성이 더 높은 Go 버전을 요구하면 해당 버전으로 전환한다. 첫 `go run`에서 모듈 갱신을 요구하면 아래처럼 임시 모듈 파일로 실행한다.

   ```sh
   export GOTOOLCHAIN=go1.27.5
   cp go.mod go.sum "$seed/"
   go run -modfile="$seed/go.mod" -mod=mod "$seed/main.go" "$seed/artifacts"
   ```

3. 부트스트랩 검증 후 같은 셸에서 `(cd "$seed/next/backend" && go install ./cmd/yongl)`을 실행한다. Go 설치 경로를 `PATH`에 추가하고 `yongl --version`을 확인한다.

## 용골 자체를 변경할 때

명령 동작은 [project](yongol/cli/services/project/), 도움말과 진단 안내는 [reference](yongol/cli/services/reference/)에서 찾는다. 이 저장소의 TANGDOWN은 [manifest](yongol/manifest.yaml)의 `tangdown: ko`을 따른다. 파싱, 검사와 생성은 형제 저장소의 `yongolcore/cli` 참조를 통해 호출한다.

```sh
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/backend && GOWORK=off go build -o ../yongl ./cmd/yongl)
./artifacts/yongl --version
./artifacts/yongl check yongol
```

생성 모듈은 로컬 소스 경로를 참조한다. 저장소를 옮기면 다시 생성하고 빌드한다. 자기 재생성 시험은 같은 환경에서 연속으로 생성한 Go 소스와 모듈 파일을 비교한다.

## 에이전트 스킬

저장소 루트에서 다음 명령으로 [용골 스킬](SKILL.md)을 설치한다.

```sh
npx skills add . --skill yongol
```

스킬은 명세 편집, 검사, 진단 해석과 재생성 절차를 안내한다. 실행 파일은 위 설치 절차로 준비한다.

[기여자](CONTRIBUTORS.md) · [MIT 라이선스](LICENSE) · [고지](NOTICE)
