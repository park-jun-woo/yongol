# 신용골 · yongl

이 저장소는 용골 CLI 자체를 용골 명세로 정의한다. [manifest](yongol/manifest.yaml)에서 OpenCLI를 선택하고 [명령 계약](yongol/cli/api/opencli.yaml)과 [기능 목록](yongol/cli/features.yaml)을 TANGO 업무에 연결한다. 빌드한 실행 파일과 Go 소스는 `artifacts/`에만 생성한다.

## 업무를 찾는 법

| 명령 | 시작 문서 | 판단과 실행 |
|---|---|---|
| `init` | [Init](yongol/cli/services/project/Init.md) | 현재 폴더 또는 지정한 폴더에 OpenCLI 시작 명세를 만든다. |
| `check` | [Check](yongol/cli/services/project/Check.md) | 검사 진단이 있으면 실패한다. lint만 있으면 성공한다. |
| `gen` | [Gen](yongol/cli/services/project/Gen.md) | 검사 또는 lint가 남으면 기존 출력 경로를 건드리기 전에 중단한다. `--out`으로 단일 진단 매뉴얼을 내보낼 수 있다. |
| `import` | [Import](yongol/cli/services/project/Import.md) | OpenAPI 작업을 호출할 수 있는 Go 패키지를 만든다. |
| 명세별 검사 | [project](yongol/cli/services/project/) | 명세 종류별로 경로와 옵션을 전달한다. |
| `help`, `explain`, 명세별 안내 | [reference](yongol/cli/services/reference/) | 진단 설명과 사용법, 문법, 코드 목록을 제공한다. |

검사와 생성의 종료 조건은 [Diagnostics](yongol/cli/services/project/Diagnostics.md)에서 함께 관리한다. 파싱과 측정, 생성, 파일 입출력 및 명세별 검사는 형제 저장소 `yongolcore`가 제공한다. 신용골의 참조 경로는 `yongolcore/cli`다.

## OpenCLI 프로젝트 시작

`yongl init [PROJECT_DIR]`은 프로젝트 폴더 이름을 바이너리와 Go 모듈 이름으로 사용한다. 이름은 영문 소문자로 시작하고 소문자, 숫자, 하이픈, 밑줄을 쓸 수 있다. 경로를 생략하면 현재 폴더를 사용한다. 기존 `yongol/`이 있으면 중단한다.

```sh
yongl init demo
cd demo
yongl check yongol
yongl gen yongol artifacts
```

생성한 `yongol/cli/services/app/Run.md`는 출력 없이 종료하는 한국어 TANGO 루트 업무다. 명령 계약과 기능 목록에 맞춰 이 업무를 작성한다.

## 로컬 빌드

Go 1.27.4와 형제 저장소 `yongolcore`, `stml`, 그리고 `../../toulminhq/` 아래 Go 모듈이 필요하다. 최초 빌드이거나 설치된 실행 파일이 구용골이면 먼저 `../yongolcore/README.md`의 부트스트랩 절차를 따른다.

신용골이 설치된 뒤에는 이 저장소에서 실행한다. `gen`은 검사 통과 후 지정한 출력 디렉터리를 교체한다. 출력 경로에 수제 파일을 두지 않는다.

```sh
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/backend && GOWORK=off go build -o ../yongl ./cmd/yongl)
./artifacts/yongl check yongol
(cd ../yongolcore && GOWORK=off go test -p 4 -count=1 ./...)
```

생성한 모듈에는 로컬 엔진 경로가 들어간다. 저장소를 옮기면 새 위치에서 다시 빌드한다. 자기 재생성 시험은 같은 환경에서 생성 소스와 모듈 파일을 비교한다. 실행 파일의 바이트 일치까지 요구하지 않는다.
