---
name: yongol
description: "용골(Yongol) 프로젝트의 명세를 작성하거나 yongl로 검사·생성할 때 사용한다. Use for yongl init, check, gen, import, diagnostic fixes, and changes to OpenCLI, OpenAPI, AsyncAPI, TANGDOWN, STML or database specs in a Yongol project."
metadata:
  author: park-jun-woo
  version: "1.1.0"
---

# 용골

## 작업 위치와 버전 확인

1. 저장소 지침과 기존 빌드 명령을 확인한다. `yongl --version`으로 실행 파일을 확인한다. 이 안내는 1.1.0 기준이다. 이전 버전이 설치돼 있으면 프로젝트에서 지정한 1.1.0 실행 파일을 찾거나 용골 저장소의 README에 따라 빌드한다.
2. `manifest.yaml`에서 `apiVersion: yongol/v1`, `kind: Project`, `metadata.name`, `metadata.version`을 확인한다. 모든 프로젝트에서 이름과 버전은 필수다. 이 파일이 있는 폴더가 검사 입력이다. 아래 예제의 `yongol`과 `artifacts`는 실제 프로젝트 경로로 바꾼다.
3. 새 CLI를 요청받은 경우에만 `yongl init demo`처럼 시작한다. 폴더 이름은 소문자로 시작하고 소문자, 숫자, 하이픈, 밑줄만 사용한다. 기존 프로젝트에서 초기화를 반복하지 않는다.

## 변경할 명세 찾기

- CLI 명령, HTTP 작업 또는 WebSocket 메시지를 변경하면 앱의 `features.yaml`, `api/opencli.yaml`, `api/openapi.yaml` 또는 `api/asyncapi.yaml`, `services/`의 TANGDOWN 문서에서 같은 작업을 찾아 이름, 입력과 출력을 대조한다.
- 계약의 종류는 manifest의 `backend.controller`가 정한다. 문자열 하나 또는 `openapi`, `opencli`, `asyncapi` 가운데 둘 이상의 목록이다. 목록에 `opencli`와 서버 계약이 함께 있으면 명령 하나의 업무가 `yongol/serve`의 `Run`을 불러야 서버가 뜬다.
- WebSocket으로 받는 op는 features의 `path`에 `RECEIVE <address>`로 적는다. 앱이 먼저 보내는 메시지는 op가 아니라 AsyncAPI의 `action: send`이고 TANGDOWN에서 `yongol/async`로 부른다. 서버의 보내기를 트랜잭션 안에서 부르면 커밋한 뒤에 부른 순서대로 나가고, 롤백하면 나가지 않는다. features의 `publish`·`topics`는 이와 별개인 프로세스 안 메모리 큐다.
- AsyncAPI 코드는 protocol이 `ws`·`wss`일 때만 생성한다. `backend.controller`에 `asyncapi`가 있으면 서버이고, 없고 업무가 `yongol/async`의 `Frames`를 부르면 바깥 서버에 접속하는 클라이언트다. 둘 다 아니면 문서를 읽지 않는다. 클라이언트의 protocol을 지어내지 않는다. 클라이언트는 메시지를 읽고 쓰는 코드만 생성하므로 접속은 `custom/pkg`에 두고, 명령의 업무가 `yongol/async`의 `Frames`를 넘긴다(`yongl asyncapi grammar` 9~11절). TLS 설정에는 경로나 키가 아니라 환경 변수의 이름을 적는다.
- API 키, 외부 로그인, 2단계 인증은 manifest `backend.auth`의 `api_key`, `oidc`, `mfa`로 켜고 업무에서 `yongol/apikey`, `yongol/oidc`, `yongol/mfa`를 부른다. 비밀 값 대신 환경 변수의 이름을 적는다. 2단계 인증을 켜면 외부 로그인의 콜백을 포함한 모든 로그인 업무가 토큰을 내기 전에 `yongol/mfa`의 `Next`를 부른다. 쓰기 전에 `yongl manifest grammar`의 "남는 위험"을 읽는다.
- TANGDOWN은 manifest의 언어 설정과 주변 문서 형식을 따른다. 초기화한 CLI는 한국어 `cli/services/app/Run.md`에서 시작한다. 용골 자체의 TANGDOWN 명세도 한국어로 작성한다.
- 어느 계약을 쓰든 사용자 RuleFunc·DoFunc은 `<app>/custom/pkg/`에 두고 TANGDOWN에서 `consumer/pkg/<패키지>`로 참조한다. `gen`으로 복사된 `backend/pkg/`는 직접 편집하지 않는다.
- 데이터 변경은 `dbs/<DB>/`의 DDL과 `models/<featureId>/`의 sqlc 쿼리를 함께 살핀다. 화면 변경은 앱의 `frontend/`, `style.css`, 관련 API와 Hurl 시험을 대조한다.
- 외부 OpenAPI 3 작업을 TANGDOWN에서 호출할 때는 `yongl import OPENAPI OUT`으로 Go 패키지를 생성할 수 있다. 입력 문서와 출력 폴더를 먼저 확인한다.
- 문법과 경로는 설치된 CLI에서 확인한다. 예를 들어 `yongl tangdown help`와 `yongl tangdown grammar`를 실행한다. 같은 형식으로 features, manifest, opencli, openapi, asyncapi, ddl, models, stml, style, hurl을 조회할 수 있다.

## 검사하고 수정하기

```sh
yongl opencli check yongol/cli/api/opencli.yaml
yongl check yongol
```

변경한 명세의 단독 검사를 먼저 실행한 뒤 전체 검사를 실행한다. 단독 오류가 남은 명세는 교차 검사에서 빠질 수 있다. 경로와 진단의 `basis`, `fix`를 읽고 원본을 고친다. 예를 들어 `yongl features codes`에서 코드를 찾고 `yongl explain FTP-002`로 의미와 예시를 본다. 구조화된 결과가 필요하면 `yongl check --json yongol`을 사용한다.

사용법 오류는 종료 코드 2다. 전체 검사에서 check 오류가 있으면 1이고 lint만 있으면 0이다. 생성하려면 두 수가 모두 0이어야 한다. 스타일이 있으면 검사와 생성에서 사용할 Tailwind CSS v4 실행 파일을 `YONGOL_TAILWIND_CLI`로 지정한다.

## 생성과 확인

생성이 요청되거나 프로젝트 빌드에 필요한 경우에만 실행한다. `gen`은 기존 출력 폴더를 지우므로 경로와 내용을 확인하고 저장소의 삭제 승인 규칙을 따른다. 수제 파일이나 미확인 변경이 있으면 별도 빈 출력 경로를 사용한다. 생성물의 문제는 원본 명세나 생성기에서 수정한다.

```sh
yongl gen yongol artifacts
```

생성한 백엔드는 `artifacts/backend`에서 프로젝트 빌드 절차로 확인한다. 용골 자체를 수정했다면 그 폴더에서 `GOWORK=off go build -o ../yongl ./cmd/yongl`을 실행하고 저장소 루트에서 `./artifacts/yongl check yongol`로 새 실행 파일을 검증한다. 용골의 Go 엔진은 `yongol/cli/custom/pkg/`에 있으며 시험은 `yongol/cli/custom/`에서 `GOWORK=off go test ./...`로 돌린다. 변경한 명세, 검사와 lint 수, 생성 경로, 실행한 시험과 생략한 시험을 보고한다.
