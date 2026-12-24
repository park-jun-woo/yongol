# Update contract status

gozhip `service/contract/UpdateContractStatus.ssac`: permission (403) → lookup (404) → state transition (409) → status update.
The legacy code checked permission before the row lookup (it reads the role only). Here too the permission case reads only `current-claim`, used directly as a do condition (`계약`.`계약 관리 권한`).

## tangdown:Subject
- this document is `UpdateContractStatus` of `contract`

## tangdown:See
- see `모델` from `yongol/model`
- see `error` from `tangstd/errors`
- see `response` from `tangstd/response`
- see `계약` from `..`
- see `expression` from `tangstd/expression`

## tangdown:Rules
- `계약 있음` uses `expression`.`IsNotEmpty` with {value: ctx["contracts"]}

## tangdown:Cases
- in case of `계약 확인`
  1. `계약 있음` is a general rule
- in case of `상태 확인`
  1. `전이 확인` is a general rule checking `계약`.`계약 전이 가능`

## tangdown:Provides
- provides `UpdateContractStatus`
  1. do `error`.`Response` with {code: 403, message: "Forbidden"} unless `계약`.`계약 관리 권한`
  2. do `모델`.`ContractFindByID` with {id: ctx["request"]["contract-id"]} into {result: ctx["contracts"]}
  3. do `error`.`Response` with {code: 404, message: "Contract not found"} unless `계약 확인`
  4. do `error`.`Response` with {code: 409, message: "Invalid status transition"} unless `상태 확인`
  5. do `모델`.`ContractUpdateStatus` with {id: ctx["request"]["contract-id"], status: ctx["request"]["status"]} into {result: ctx["contracts"]}
  6. do `response`.`JSON` with {id: ctx["contracts"]["id"], status: ctx["request"]["status"]}
