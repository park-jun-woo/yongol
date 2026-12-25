# OpenCLI

CLI 전용 프로젝트의 manifest.yaml에 `backend.controller: opencli`와 `frontend.enabled: false`를 적는다. OpenAPI를 함께 선언하면 `frontend.enabled: true`로 STML 화면도 생성할 수 있다.
HTTP API나 WebSocket 서버도 있는 프로젝트는 `backend.controller: [openapi, opencli]`, `[opencli, asyncapi]`처럼 목록으로 적고, 명령을 내는 app에만 `api/opencli.yaml`을 둔다. features에서는 명령 path를 가진 op만 이 계약과 맞춘다([features 문법](../features/GRAMMAR.md)의 "복합에서의 path").
앱마다 `api/opencli.yaml` 파일 하나를 둔다. 명세는 https://opencli.dev/specification 의 1.0.0-alpha.16이다.

```yaml
opencliVersion: 1.0.0-alpha.16
info: {title: Tool, version: "1.0.0", binary: tool}
commands:
  tool check:
    kind: action
    x-tangdown: Check
    args:
      - {name: path, type: string, required: true}
    flags:
      - {name: json, type: boolean, default: false}
```

`features.yaml`의 해당 기능에 `op: Check`, `path: tool check`를 적고
`services/<feature>/Check.md`에 같은 이름의 TANGDOWN 업무를 선언한다.
`x-tangdown`를 생략하면 바이너리 이름을 뺀 경로를 PascalCase로 바꾼다.
예를 들어 `tool user list`는 `UserList`를 호출한다. 루트 업무는 바이너리 이름을 사용한다.
`kind: group`은 하위 명령을 모으므로 업무에 연결하지 않는다.

위치 인자와 플래그는 선언한 이름 그대로 맥락["request"]에 들어간다.
플래그는 맥락["query"]에서도 읽을 수 있다.
전역·지역 플래그와 인자는 서로 다른 이름을 사용한다. 한 플래그당 단축 이름 하나를 허용한다.
도움말과 버전에 쓰는 --help, -h, --version, -v는 예약되어 있다.
alternativeSources에는 현재 $ENV만 사용할 수 있다.

### 생략과 빈값을 구분하는 옵션

옵션을 생략한 것 자체에 뜻이 있으면 `default`를 적지 않는다. `default: ""`를 적으면 생략해도 빈 문자열이 들어가 `--recipient ""`와 구분할 수 없다.

```yaml
commands:
  tool compose:
    kind: action
    flags:
      - {name: recipient, type: string}          # 생략하면 값이 없다
      - {name: title, type: string, default: ""} # 생략해도 ""다
```

| 실행 | 맥락["request"]["recipient"] | 맥락["request"]["title"] |
|---|---|---|
| `tool compose` | 키가 없음(읽으면 null) | `""` |
| `tool compose --recipient ""` | `""` | `""` |
| `tool compose --recipient a` | `"a"` | `""` |

기본값이 없어도 생략하면 `false`가 들어가는 `boolean`과, `alternativeSources`의 환경 변수가 있는 옵션은 다르다. 환경 변수가 빈 문자열로 설정되어 있으면 빈값을 준 것으로 본다.

## 표준 입력으로 JSON 받기

위치 인자는 프로세스 목록과 셸 기록에 남을 수 있다. 민감한 JSON을 받는 action에는 `x-yongol-stdin`에 인자 이름을 적는다. 그 인자는 이 명령의 유일한 인자이고 `type: string`, `required: true`여야 하며 `variadic`과 `passthrough`는 쓸 수 없다. 어기면 OCP-002다.

```yaml
commands:
  tool check:
    kind: action
    x-yongol-stdin: input
    args:
      - {name: input, type: string, required: true}
```

```sh
tool check < event.json
```

- 업무는 전과 같이 맥락["request"]["input"]에서 문자열로 읽는다. 앞뒤 공백과 숫자 표기를 포함해 받은 원문 그대로다.
- 생성한 명령은 위치 인자를 받지 않는다. 옵션은 그대로 쓴다. 옵션의 값은 여전히 프로세스 목록에 남는다.
- 표준 입력은 UTF-8 JSON 문서 하나다. 빈 입력(공백뿐인 입력 포함), 문서 여러 개, 같은 객체 안의 중복 키를 거절한다. 키는 이스케이프를 푼 이름으로 비교한다. `null`과 `{}`는 유효한 문서다.
- 한도는 앞뒤 공백을 포함해 1 MiB(1048576바이트)이고 그 크기까지 받는다. 넘으면 나머지를 기다리지 않고 거절한다.
- 거절은 업무를 시작하기 전의 사용법 오류(BAD_USER_INPUT_ERROR, 기본 종료 코드 2)다. 이때의 오류 문구와 루트 help에 전달하는 `usage-error`에는 입력과 인자의 원문을 싣지 않는다. 업무가 직접 만드는 오류와 출력은 업무가 책임진다.
- `--help`에 입력 형식과 한도가 표시된다. 아래 "명령 사용법 오류"처럼 직접 만든 help가 `--help`를 맡는 CLI에서는 그 help가 안내한다.
- `x-yongol-stdin`을 적지 않은 명령은 바뀌지 않는다.

## 서버를 띄우는 명령

`backend.controller`에 `opencli`와 함께 `openapi`나 `asyncapi`가 있는 프로젝트에서는 명령이 서버를 띄운다. 내장 참조 `yongol/serve`의 `Run`을 부르는 업무를 명령에 잇는다. 이름은 자유다.

```yaml
commands:
  tool serve: {kind: action, x-tangdown: Serve}
```

```markdown
## tangdown:참조
- `서버` 는 `yongol/serve` 에서 참조한다

## tangdown:업무
- `Serve` 를 한다면
  1. `서버`.`Run` 한다
```

- 그런 명령이 어느 app에도 없으면 OCTGV-002다. 같은 앱의 다른 업무를 거쳐 불러도 된다. 프로젝트에 하나면 충분하고, `Run`은 모든 app의 HTTP API와 WebSocket 서버를 함께 띄운다.
- `Run`은 SIGINT, SIGTERM 또는 리스너 오류까지 돌아오지 않는다. 신호를 받으면 새 요청과 접속을 받지 않고 처리 중인 요청과 메시지를 10초까지 기다린 뒤 돌아온다. WebSocket 연결은 코드 1001로 닫는다. 이때 명령은 다음 단계로 이어지고, 그 단계들이 성공하면 0으로 끝난다. 리스너 오류는 업무의 실패다.
- `Run` 뒤 단계에서 맥락의 Go context는 같은 신호로 이미 취소되어 있다. DB 쿼리처럼 그 context를 쓰는 단계는 실패하고 명령은 130으로 끝난다. 종료할 때의 기록과 정리는 사용자 Go 코드에서 `context.WithoutCancel`로 새 기한을 두고 한다.
- `Run` 앞 단계에서 시작한 사용자 백그라운드 작업은 맥락의 Go context가 취소될 때 끝내면 된다. 같은 신호에 취소된다.
- `Run`을 부르는 업무에는 트랜잭션을 열지 않는다. 서버가 도는 동안 열려 있게 되기 때문이다.
- features의 `publish`·`topics`가 쓰는 프로세스 안 큐는 `Run`이 시작하고 정리한다. `Run`이 돌지 않는 명령에서 발행하면 실패한다.

## 출력과 종료

`backend.module`을 선언하면 앱별 진입점이 `backend/cmd/<info.binary>/main.go`에 생성된다.
`response.JSON`의 본문은 stdout에 JSON으로 출력한다.
`NoContent` 또는 응답이 없는 업무는 stdout을 비워 두며 오류는 stderr로 보낸다.

`exitCodes`는 명령별 선언, global 선언, 기본값 순으로 찾는다.
기본 종료 코드는 성공 0, 사용법 오류 2, 실행 오류 1, 취소 130이다.
취소 신호는 SIGINT다. 서버 계약(`openapi`, `asyncapi`)도 있는 프로젝트의 명령은 SIGTERM도 받는다.

| 업무 오류 | OpenCLI status |
|---|---|
| 400, 422 | BAD_USER_INPUT_ERROR |
| 401 | UNAUTHENTICATED_ERROR |
| 403 | UNAUTHORIZED_ERROR |
| 501 | NOT_IMPLEMENTED_ERROR |
| 그 밖의 실행 오류 | INTERNAL_CLI_ERROR |

종료 값 0은 OK에만 사용한다. 실패 상태에는 1~255를 지정한다. 같은 범위에서 상태를 중복 선언할 수 없다.

## 진단 목록

앱의 [features.yaml](../features/GRAMMAR.md)에서 해당 op의 diagnostics에 규칙을 선언한다.
생성기는 그 명령에만 목록을 넣고 도움말에 코드와 요약을 붙인다.
진단을 선언한 명령은 위치 인자나 전역·지역 옵션에 catalog를 쓸 수 없다.
업무는 맥락["request"]["catalog"]를 diagnostic.Begin에 전달하고 FromJudgment와 Report로 결과를 모아 출력한다.

## 명령 사용법 오류

루트의 명시적인 `help` 업무가 `request["usage-error"]`를 읽으면 CLI는 업무를 시작하기 전에 발생한 인수·옵션 오류를 이 업무에 전달한다. 이 키는 루트 help의 사용자 입력 이름으로 쓸 수 없다. 오류가 없을 때는 값이 없다.

오류 객체에는 명령 경로 `command`, 파서 문구 `message`, 옵션 오류 여부 `flag`, 위치 인자 해석에 실패한 경우의 인자 목록 `args`, 하위 명령 유무 `group`이 들어간다. 해당 업무가 오류를 반환하면 CLI는 그 메시지를 표준 오류에 쓰고 사용법 오류로 종료한다. 업무 실행 중의 오류는 원래 업무가 처리한다.

이 형태로 help를 제공하면 `-h`와 `--help`는 현재 명령에서 가장 가까운 상위의 명시적인 help 업무를 사용한다. 상위에 별도 help가 없으면 루트 도움말을 보여 준다.
