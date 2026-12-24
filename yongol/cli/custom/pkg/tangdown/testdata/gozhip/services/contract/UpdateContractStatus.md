# 계약 상태 바꾸기

gozhip `service/contract/UpdateContractStatus.ssac`: 권한(403) → 조회(404) → 상태 전이(409) → 상태 바꾸기.
레거시는 행 조회 전에 권한을 봤다(역할만 보므로). 여기서도 권한 사안은 `current-claim`만 읽고, do 조건에서 바로 쓴다(`계약`.`계약 관리 권한`).

## tangdown:주제
- 이 문서는 `contract` 의 `UpdateContractStatus` 이다

## tangdown:참조
- `모델` 은 `yongol/model` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `계약` 은 `..` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `계약 있음` 은 {value: 맥락["contracts"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다

## tangdown:사안
- `계약 확인` 의 경우에
  1. `계약 있음` 은 일반 규칙이다
- `상태 확인` 의 경우에
  1. `전이 확인` 은 `계약`.`계약 전이 가능` 판정 쓰는 일반 규칙이다

## tangdown:업무
- `UpdateContractStatus` 를 한다면
  1. `계약`.`계약 관리 권한` 이 아니면 {code: 403, message: "Forbidden"} 로 `error`.`Response` 한다
  2. {id: 맥락["request"]["contract-id"]} 로 `모델`.`ContractFindByID` 해서 {result: 맥락["contracts"]} 에 쓴다
  3. `계약 확인` 이 아니면 {code: 404, message: "Contract not found"} 로 `error`.`Response` 한다
  4. `상태 확인` 이 아니면 {code: 409, message: "Invalid status transition"} 로 `error`.`Response` 한다
  5. {id: 맥락["request"]["contract-id"], status: 맥락["request"]["status"]} 로 `모델`.`ContractUpdateStatus` 해서 {result: 맥락["contracts"]} 에 쓴다
  6. {id: 맥락["contracts"]["id"], status: 맥락["request"]["status"]} 로 `response`.`JSON` 한다
